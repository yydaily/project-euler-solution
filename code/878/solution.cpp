#include <iostream>
#include <vector>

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
    if (a == 0 && b == 0) return 0;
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
    if (m == 0) return 1;
    int levels = 0;
    for (long long x = n; x >= side; x >>= 1) ++levels;
    std::vector<long long> first(side), second(side);
    std::vector<int> squares(side), products(side);
    for (int i = 0; i < side; ++i) {
        squares[i] = product(i, i);
        long long x = 0, y = i;
        for (int step = 0; step < levels; ++step) {
            long long next = x ^ (y << 1);
            x = y;
            y = next;
        }
        first[i] = x;
        second[i] = y;
    }
    for (int b = 0; b < side && b <= n; ++b) {
        for (int a = 0; a <= b; ++a) {
            products[a] = (products[a >> 1] << 1) ^ ((a & 1) != 0 ? b : 0);
            int k = squares[a ^ b] ^ (products[a] << 1);
            if (k > m) continue;
            ++count;
            if (levels > 0 && b >= side/2)
                count += levels-1 + ((first[a] ^ second[b]) <= n ? 1 : 0);
            if (levels > 0 && a >= side/2 && a != b)
                count += levels-1 + ((first[b] ^ second[a]) <= n ? 1 : 0);
        }
    }
    return count;
}

int main() {
    std::cout << solve(100000000000000000LL, 1000000) << '\n';
}
