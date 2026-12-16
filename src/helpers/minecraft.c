//
// Created by jgj52 on 12/16/26.
//
#include <stdint.h>
#include <stdio.h>

int read_varint(const uint8_t *buf, ssize_t max_len, ssize_t *offset, int32_t *out) {
    int32_t value = 0;
    int position = 0;

    while (*offset < max_len && position < 35) {
        uint8_t current_byte = buf[(*offset)++];

        value |= (int32_t)(current_byte & 0x7F) << position;

        if ((current_byte & 0x80) == 0) {
            *out = value;
            return 1;
        }

        position += 7;
    }

    return 0;
}