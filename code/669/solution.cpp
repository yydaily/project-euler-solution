#include <iostream>
#include <vector>

long long seat(long long n, long long position) {
    long long b = 1, f = 2;
    while (f < n) {
        long long next = f + b;
        b = f;
        f = next;
    }
    long long r = n - position;
    long long z = 0;
    // Compute the multiple of b without overflowing a signed 64-bit integer.
    for (long long j = (r + 1) / 2; j > 0; j /= 2) {
        if (j % 2 == 1) z = (z + b) % n;
        b = (b + b) % n;
    }
    return r % 2 == 1 ? z : n - z;
}

int main() {
    std::cout << seat(99194853094755497LL, 10000000000000000LL) << '\n';
}
