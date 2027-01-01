#include <iostream>
#include <vector>
int degree(int x) {
    return 31 - __builtin_clz(x);
}

long long solve(int n) {
    if (n < 2) return n+1;
    int top = degree(n);
    std::vector<unsigned char> bad(1 << (top-1));
    // Gray code on the nonconstant coefficients of the odd multiplier.
    for (int d = 1; 2*d < top; ++d) {
        for (int u = (1 << d)+1; u < (1 << (d+1)); u += 2) {
            int square = 0;
            for (int j = 0; j <= d; ++j)
                square |= ((u >> j) & 1) << (2*j);
            int v = square;
            bad[v >> 1] = 1;
            for (int i = 1; i < (1 << (top-2*d-1)); ++i) {
                v ^= square << (__builtin_ctz(i)+1);
                bad[v >> 1] = 1;
            }
        }
    }

    long long total = n+1;
    for (int u = 1; u <= n/2; u += 2) {
        if (bad[u >> 1] != 0) continue;
        int end = 1 << ((top-degree(u))/2+1);
        int v = 0, left = 0, right = 0;
        for (int i = 1; i < end; ++i) {
            v ^= u << (2*__builtin_ctz(i));
            if (v <= n) ++left;
            if (v <= n/2) ++right;
        }
        total += left*right;
    }
    return total;
}

int main() {
    std::cout << solve(10000000) << '\n';
}
