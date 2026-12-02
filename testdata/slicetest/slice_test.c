// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Ebitengine Authors

#include <stddef.h>
#include <string.h>

static char buf[256];

const char *join_strings(const char **strs) {
    buf[0] = '\0';
    if (strs == NULL) {
        return "(null)";
    }
    for (size_t i = 0; strs[i] != NULL; i++) {
        if (i > 0) {
            strcat(buf, ",");
        }
        strcat(buf, strs[i]);
    }
    return buf;
}

static const char *items[] = {"alpha", "beta", "gamma", NULL};

const char **get_strings(int empty) {
    if (empty) {
        return NULL;
    }
    return items;
}

float sum_floats4(const float v[4]) {
    return v[0] + v[1] + v[2] + v[3];
}

// The eight leading integers fill the arm64 integer registers, so the
// arguments after them are passed on the stack. The int before each pointer
// checks that the pointer is aligned to 8 bytes.
const char *stack_join_strings(long a1, long a2, long a3, long a4,
                               long a5, long a6, long a7, long a8,
                               int before, const char **strs, int after) {
    if (a1 + a2 + a3 + a4 + a5 + a6 + a7 + a8 != 36 || before != 7 || after != 9) {
        return "(bad ints)";
    }
    return join_strings(strs);
}

int stack_sum_ints4(long a1, long a2, long a3, long a4,
                    long a5, long a6, long a7, long a8,
                    int before, const int v[4], int after) {
    if (before != 7 || after != 9) {
        return -1;
    }
    return (int)(a1 + a2 + a3 + a4 + a5 + a6 + a7 + a8) + v[0] + v[1] + v[2] + v[3];
}
