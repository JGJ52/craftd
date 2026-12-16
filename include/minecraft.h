//
// Created by jgj52 on 12/16/26.
//

#ifndef CRAFTD_MINECRAFT_H
#define CRAFTD_MINECRAFT_H
#include <stdint.h>
#include <stdio.h>

int read_varint(uint8_t *buf, ssize_t max_len, ssize_t *offset, int32_t *out);
int write_varint(uint8_t *buf, ssize_t max_len, ssize_t *offset, int32_t value);
int send_packet(int sock, int32_t packet_id, const uint8_t *data, size_t data_len);

#endif //CRAFTD_MINECRAFT_H
