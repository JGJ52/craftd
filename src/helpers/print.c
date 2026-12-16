//
// Created by jgj52 on 12/16/26.
//

#include <stdio.h>
#include <stdarg.h>

int print(const char *format, ...) {
    va_list ap;

    va_start(ap, format);
    const int result = vprintf(format, ap);
    va_end(ap);

    if (result < 0 || putchar('\n') == EOF) return EOF;

    return result;
}