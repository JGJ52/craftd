//
// Created by jgj52 on 12/16/26.
//

#include <stdarg.h>
#include <stddef.h>
#include <stdio.h>

int format_json(char *json, size_t max_len, const char *fmt, ...) {
    if (max_len < 3) return -1;

    json[0] = '{';

    va_list ap;

    va_start(ap, fmt);
    int len = vsnprintf(json + 1, max_len - 2, fmt, ap);
    va_end(ap);

    if (len < 0 || (size_t)len >= max_len - 2) {
        json[0] = '\0';
        return -1;
    }

    for (int i = 1; i <= len; i++) {
        if (json[i] == '\'') {
            json[i] = '"';
        }
    }

    json[len + 1] = '}';
    json[len + 2] = '\0';

    return len + 2;
}