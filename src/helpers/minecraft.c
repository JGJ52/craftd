//
// Created by jgj52 on 12/16/26.
//
#include <stdint.h>
#include <stdio.h>
#include <sys/socket.h>

int read_varint(uint8_t *buf, ssize_t max_len, ssize_t *offset, int32_t *out) {
    int32_t value = 0;
    int position = 0;

    while (*offset < max_len && position < 35) {
        uint8_t current_byte = buf[(*offset)++];

        value |= (current_byte & 0x7F) << position;

        if ((current_byte & 0x80) == 0) {
            *out = value;
            return 1;
        }

        position += 7;
    }

    return 0;
}

int write_varint(uint8_t *buf, ssize_t max_len, ssize_t *offset, int32_t value) {
    uint32_t uval = (uint32_t)value;

    while (*offset < max_len) {
        if ((uval & ~0x7FU) == 0) {
            buf[(*offset)++] = (uint8_t)uval;
            return 1;
        }

        buf[(*offset)++] = (uint8_t)((uval & 0x7F) | 0x80);
        uval >>= 7;
    }

    return 0;
}

int send_all(int sock, const uint8_t *buf, size_t len) {
    size_t total = 0;
    while (total < len) {
        ssize_t sent = send(sock, buf + total, len - total, 0);
        if (sent <= 0) {
            return 0;
        }
        total += (size_t)sent;
    }
    return 1;
}

int send_packet(int sock, int32_t packet_id, const uint8_t *data, size_t data_len) {
    uint8_t id_buf[5];
    ssize_t id_len = 0;
    if (!write_varint(id_buf, sizeof(id_buf), &id_len, packet_id)) {
        return 0;
    }

    int32_t packet_len = (int32_t)(id_len + (ssize_t)data_len);
    uint8_t len_buf[5];
    ssize_t len_bytes = 0;
    if (!write_varint(len_buf, sizeof(len_buf), &len_bytes, packet_len)) {
        return 0;
    }

    if (!send_all(sock, len_buf, (size_t)len_bytes)) return 0;
    if (!send_all(sock, id_buf, (size_t)id_len)) return 0;
    if (data_len > 0 && !send_all(sock, data, data_len)) return 0;

    return 1;
}