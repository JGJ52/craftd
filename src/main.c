#include <errno.h>
#include <limits.h>
#include <stdio.h>
#include <netinet/in.h>
#include <netinet/tcp.h>
#include <string.h>
#include <sys/socket.h>
#include <arpa/inet.h>
#include <stdlib.h>
#include <unistd.h>
#include <openssl/types.h>
#include <uuid/uuid.h>
#include <openssl/rand.h>

#include "print.h"
#include "minecraft.h"
#include "json.h"
#include "packetid.h"
#include "rsa.h"

enum ConnectionState {
    STATE_HANDSHAKING,
    STATE_STATUS,
    STATE_LOGIN,
    STATE_PLAY
};

int main() {
    print("Starting craftd");

    EVP_PKEY *key = rsa_generate_key(2048);
    if (key == nullptr) {
        print("Key generation failed");
        return 1;
    }

    const int socketD = socket(AF_INET6, SOCK_STREAM, 0);
    if (socketD == -1) {
        print("Creating socket failed");
        return 1;
    }

    bool brackets = true;
    const char* host = getenv("CRAFTD_HOST");
    const char* portEnv = getenv("CRAFTD_PORT");
    int port = 25565;
    if (portEnv != nullptr && *portEnv != '\0') {
        char *endptr;
        errno = 0;

        const long parsed = strtol(portEnv, &endptr, 10);

        if (errno == 0 && *endptr == '\0' && parsed >= INT_MIN && parsed <= INT_MAX) {
            port = (int) parsed; // coming from java im gonna cast like this
        }
    }

    if (host == nullptr) {
        host = "::";
    }

    constexpr int yes = 1;
    setsockopt(socketD, SOL_SOCKET, SO_REUSEADDR, &yes, sizeof(yes));
    constexpr int no = 0;
    setsockopt(socketD, IPPROTO_IPV6, IPV6_V6ONLY, &no, sizeof(no));
    struct sockaddr_in6 server = {0};

    server.sin6_family = AF_INET6;
    server.sin6_port = htons(port);
    if (inet_pton(AF_INET6, host, &server.sin6_addr) != 1) {
        brackets = false;
        char mapped_host[INET6_ADDRSTRLEN];
        snprintf(mapped_host, INET6_ADDRSTRLEN, "::ffff:%s", host);

        if (inet_pton(AF_INET6, mapped_host, &server.sin6_addr) != 1) {
            print("Invalid host address");
            return 1;
        }
    }

    if (bind(socketD, (struct sockaddr*) &server, sizeof(server)) != 0) {
        print("Binding socket failed");
        return 1;
    }
    print("Listening on %s%s%s:%d", brackets ? "[" : "", host, brackets ? "]" : "", ntohs(server.sin6_port));

    if (listen(socketD, 1) == -1) {
        print("Listen failed");
        return 1;
    }

    while (true) {
        const int client = accept(socketD, nullptr, nullptr);
        if (client == -1) {
            print("Accept failed");
            continue;
        }
        setsockopt(client, IPPROTO_TCP, TCP_NODELAY, &yes, sizeof(yes));

        enum ConnectionState state = STATE_HANDSHAKING;
        int32_t protocolVersion = 0, addrLen = 0, intent = 0;
        char serverAddress[256] = {0};
        uint16_t serverPort;
        uint8_t* content = nullptr;
        unsigned char* pubkey = nullptr;

        uuid_t uuid;
        char name[17];

        while (true) {
            free(content);
            content = nullptr;
            uint8_t packet[5];
            const ssize_t received = recv(client, packet, sizeof(packet), 0);

            if (received <= 0) break;

            ssize_t offset = 0;
            int32_t size = 0;
            if (!read_varint(packet, received, &offset, &size)) break;
            if (size <= 0 || size > 2097152) break;

            const ssize_t remaining = received - offset; // how much is left in this read from the contents of the packet
            if (remaining > size) break;

            content = malloc(size);
            if (!content) break;
            size_t contentReceived = (size_t) remaining;

            if (contentReceived > 0) memcpy(content, packet + offset, contentReceived);

            while (contentReceived < (size_t) size) {
                const ssize_t n = recv(client, content + contentReceived, (size_t) size - contentReceived, 0);

                if (n <= 0) goto disconnected;

                contentReceived += (size_t) n;
            }

            offset = 0;
            int32_t packetId = 0;

            if (!read_varint(content, size, &offset, &packetId)) break;

            switch (packetId) {
                case HANDSHAKE: {
                    switch (state) {
                        case STATE_STATUS: {
                            char json[512];
                            const int jsonLen = format_json(json, sizeof(json),
                                "'version':{'name':'1.8-26.3', 'protocol':%d},"
                                "'players':{'max':1,'online':0,'sample':[]},"
                                "'description':{'text':'craftd'}",
                            protocolVersion);
                            if (jsonLen < 0) goto disconnected;

                            uint8_t payload[520];
                            offset = 0;
                            if (!write_varint(payload,sizeof(payload), &offset, jsonLen)) goto disconnected;

                            memcpy(payload + offset, json, (size_t) jsonLen);
                            offset += jsonLen;

                            if (!send_packet(client, 0x00, payload, (size_t) offset)) goto disconnected;
                            break;
                        }
                        case STATE_LOGIN: {
                            int32_t nameLen;
                            read_varint(content, size, &offset, &nameLen);
                            memcpy(name, content + offset, nameLen);
                            name[nameLen] = '\0';
                            offset += nameLen;

                            memcpy(uuid, content + offset, 16);
                            offset += 16;

                            char uuidS[37];
                            uuid_unparse(uuid, uuidS);

                            size_t pubkeyLen = 0;

                            if (rsa_pubkey_der(key, &pubkey, &pubkeyLen)) {
                                uint8_t payload[360];
                                offset = 0;

                                constexpr char serverId[] = "";
                                memcpy(payload + offset, serverId, sizeof(serverId));
                                offset += sizeof(serverId);

                                if (!write_varint(payload,sizeof(payload), &offset, (int32_t) pubkeyLen)) goto disconnected;
                                memcpy(payload + offset, pubkey, pubkeyLen);
                                offset += (int32_t) pubkeyLen;

                                uint8_t verifyToken[4];
                                if (RAND_bytes(verifyToken, sizeof(verifyToken)) != 1) goto disconnected;

                                if (!write_varint(payload, sizeof(payload), &offset, sizeof(verifyToken))) goto disconnected;
                                memcpy(payload + offset, verifyToken, sizeof(verifyToken));
                                offset += sizeof(verifyToken);

                                if (protocolVersion >= 766) {
                                    payload[offset++] = 1;
                                }

                                if (!send_packet(client, 0x01, payload, (size_t) offset)) goto disconnected;

                                free(pubkey);
                                pubkey = nullptr;
                            } else goto disconnected;

                            break;
                        }
                        default: {
                            if (
                                !read_varint(content, size, &offset, &protocolVersion) ||
                                !read_varint(content, size, &offset, &addrLen) || addrLen < 0 || addrLen > 255
                            ) goto disconnected;
                            if (offset + addrLen + sizeof(uint16_t) > size) goto disconnected;

                            memcpy(serverAddress, content + offset, addrLen);
                            offset += addrLen;

                            uint16_t rawPort;
                            memcpy(&rawPort, content + offset, sizeof(rawPort));
                            serverPort = ntohs(rawPort);
                            offset += sizeof(rawPort);

                            if (!read_varint(content, size, &offset, &intent)) goto disconnected;

                            state = intent;
                            break;
                        }
                    }
                    break;
                }
                case PING: {
                    switch (state) {
                        case STATE_STATUS: {
                            send_packet(client, 0x01, content + offset, size - offset);
                            break;
                        }
                        case STATE_LOGIN: {
                            // enc res
                        }
                        default:
                            break;
                    }
                    break;
                }
                default:
                    break;
            }
        }

        disconnected: {
            free(content);
            free(pubkey);
            close(client);
        }
    }
}
