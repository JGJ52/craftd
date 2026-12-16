//
// Created by jgj52 on 12/16/26.
//

#ifndef CRAFTD_MINECRAFT_H
#define CRAFTD_MINECRAFT_H
#include <stdint.h>
#include <stdio.h>

int read_varint(const uint8_t *buf, const ssize_t max_len, ssize_t *offset, int32_t *out);

#endif //CRAFTD_MINECRAFT_H
