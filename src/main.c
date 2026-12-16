#include <errno.h>
#include <limits.h>
#include <stdio.h>
#include <netinet/in.h>
#include <string.h>
#include <sys/socket.h>
#include <arpa/inet.h>
#include <stdlib.h>
#include <unistd.h>

#include "print.h"

int main() {
    print("Starting craftd");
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

        close(client);
    }
}
