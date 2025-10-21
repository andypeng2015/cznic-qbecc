#include <stdio.h>
#include <stdint.h>
#include <stdbool.h>
#include <limits.h>

// Macro to run a test and print the result
#define RUN_TEST(description, test_function) \
    do { \
        printf("Testing: %s\n", description); \
        if (test_function) { \
            printf("  [ \x1b[32mPASS\x1b[0m ]\n"); \
            pass_count++; \
        } else { \
            printf("  [ \x1b[31mFAIL\x1b[0m ]\n"); \
            fail_count++; \
        } \
        total_count++; \
    } while (0)

// Global counters for test results
int pass_count = 0;
int fail_count = 0;
int total_count = 0;

// --- Test Functions for __builtin_add_overflow ---

bool test_add_int64_no_overflow() {
    int64_t a = 100;
    int64_t b = 200;
    int64_t result;
    bool overflow = __builtin_add_overflow(a, b, &result);
    return !overflow && (result == 300);
}

bool test_add_int64_positive_overflow() {
    int64_t a = INT64_MAX - 10;
    int64_t b = 20;
    int64_t result;
    bool overflow = __builtin_add_overflow(a, b, &result);
    return overflow;
}

bool test_add_int64_negative_overflow() {
    int64_t a = INT64_MIN + 10;
    int64_t b = -20;
    int64_t result;
    bool overflow = __builtin_add_overflow(a, b, &result);
    return overflow;
}

bool test_add_uint64_no_overflow() {
    uint64_t a = 500;
    uint64_t b = 1500;
    uint64_t result;
    bool overflow = __builtin_add_overflow(a, b, &result);
    return !overflow && (result == 2000);
}

bool test_add_uint64_overflow() {
    uint64_t a = UINT64_MAX - 100;
    uint64_t b = 200;
    uint64_t result;
    bool overflow = __builtin_add_overflow(a, b, &result);
    return overflow;
}

// --- Test Functions for __builtin_sub_overflow ---

bool test_sub_int64_no_overflow() {
    int64_t a = 500;
    int64_t b = 200;
    int64_t result;
    bool overflow = __builtin_sub_overflow(a, b, &result);
    return !overflow && (result == 300);
}

bool test_sub_int64_positive_overflow() {
    int64_t a = INT64_MAX - 10;
    int64_t b = -20;
    int64_t result;
    bool overflow = __builtin_sub_overflow(a, b, &result);
    return overflow;
}

bool test_sub_int64_negative_overflow() {
    int64_t a = INT64_MIN + 10;
    int64_t b = 20;
    int64_t result;
    bool overflow = __builtin_sub_overflow(a, b, &result);
    return overflow;
}

bool test_sub_uint64_no_overflow() {
    uint64_t a = 2000;
    uint64_t b = 500;
    uint64_t result;
    bool overflow = __builtin_sub_overflow(a, b, &result);
    return !overflow && (result == 1500);
}

bool test_sub_uint64_overflow() {
    uint64_t a = 100;
    uint64_t b = 200;
    uint64_t result;
    bool overflow = __builtin_sub_overflow(a, b, &result);
    return overflow;
}

// --- Test Functions for __builtin_mul_overflow ---

bool test_mul_int64_no_overflow() {
    int64_t a = 1000;
    int64_t b = 2000;
    int64_t result;
    bool overflow = __builtin_mul_overflow(a, b, &result);
    return !overflow && (result == 2000000);
}

bool test_mul_int64_positive_overflow() {
    int64_t a = INT64_MAX / 2;
    int64_t b = 3;
    int64_t result;
    bool overflow = __builtin_mul_overflow(a, b, &result);
    return overflow;
}

bool test_mul_int64_negative_overflow() {
    int64_t a = INT64_MIN / 2;
    int64_t b = 3;
    int64_t result;
    bool overflow = __builtin_mul_overflow(a, b, &result);
    return overflow;
}

bool test_mul_uint64_no_overflow() {
    uint64_t a = 100000;
    uint64_t b = 200000;
    uint64_t result;
    bool overflow = __builtin_mul_overflow(a, b, &result);
    return !overflow && (result == 20000000000);
}

bool test_mul_uint64_overflow() {
    uint64_t a = UINT64_MAX / 10;
    uint64_t b = 20;
    uint64_t result;
    bool overflow = __builtin_mul_overflow(a, b, &result);
    return overflow;
}


int main() {
    printf("--- Verifying __builtin_add_overflow ---\n");
    RUN_TEST("int64_t: No overflow", test_add_int64_no_overflow);
    RUN_TEST("int64_t: Positive overflow", test_add_int64_positive_overflow);
    RUN_TEST("int64_t: Negative overflow", test_add_int64_negative_overflow);
    RUN_TEST("uint64_t: No overflow", test_add_uint64_no_overflow);
    RUN_TEST("uint64_t: Overflow", test_add_uint64_overflow);

    // printf("\n--- Verifying __builtin_sub_overflow ---\n");
    RUN_TEST("int64_t: No overflow", test_sub_int64_no_overflow);
    RUN_TEST("int64_t: Positive overflow (max - negative)", test_sub_int64_positive_overflow);
    RUN_TEST("int64_t: Negative overflow (min - positive)", test_sub_int64_negative_overflow);
    RUN_TEST("uint64_t: No overflow", test_sub_uint64_no_overflow);
    RUN_TEST("uint64_t: Overflow (small - large)", test_sub_uint64_overflow);

    printf("\n--- Verifying __builtin_mul_overflow ---\n");
    RUN_TEST("int64_t: No overflow", test_mul_int64_no_overflow);
    RUN_TEST("int64_t: Positive overflow", test_mul_int64_positive_overflow);
    RUN_TEST("int64_t: Negative overflow", test_mul_int64_negative_overflow);
    RUN_TEST("uint64_t: No overflow", test_mul_uint64_no_overflow);
    RUN_TEST("uint64_t: Overflow", test_mul_uint64_overflow);

    printf("\n--- Test Summary ---\n");
    printf("Total: %d, Passed: %d, Failed: %d\n", total_count, pass_count, fail_count);

    return (fail_count > 0) ? 1 : 0;
}

