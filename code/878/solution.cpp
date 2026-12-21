#include <iostream>

int product(int a, int b) {
    int value = 0;
    while (a) {
        if (a & 1) value ^= b;
        a >>= 1;
        b <<= 1;
    }
    return value;
}

int extensions(long long a, long long b, long long n) {
    int count = 0;
    while (true) {
        long long next = a ^ (b << 1);
        if (next > n) return count;
        ++count;
        a = b;
        b = next;
    }
}

int solve(long long n, int m) {
    int side = 1, count = 0;
    while (side * side <= m) side *= 2;
    for (int b = 0; b < side && b <= n; ++b) {
        for (int a = 0; a <= b; ++a) {
            int k = product(a ^ b, a ^ b) ^ (product(a, b) << 1);
            if (k > m) continue;
            ++count;
            if (b >= side/2) count += extensions(a, b, n);
            if (a >= side/2 && a != b) count += extensions(b, a, n);
        }
    }
    return count;
}

int main() {
    std::cout << solve(100000000000000000LL, 1000000) << '\n';
}
