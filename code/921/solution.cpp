#include <iostream>

constexpr long long mod = 398874989, root = 326226736;
constexpr int width = 20000;

struct Powers {
    long long lo[width], hi[width];

    Powers(long long base) {
        lo[0] = hi[0] = 1;
        for (int i = 1; i < width; ++i) lo[i] = lo[i-1] * base % mod;
        long long step = lo[width-1] * base % mod;
        for (int i = 1; i < width; ++i) hi[i] = hi[i-1] * step % mod;
    }

    long long get(long long e) {
        return hi[e / width] * lo[e % width] % mod;
    }
};

long long fifth(long long x) {
    long long y = x*x % mod;
    return y*y % mod * x % mod;
}

long long solve(int m) {
    Powers pos(root + 2), neg(root - 2);
    long long prev = 5, e = 5, total = 0;
    for (int i = 2; i <= m; ++i) {
        long long x = pos.get(e), y = neg.get(e);
        // 271947667 is the inverse of twice the chosen square root.
        long long p = (x + y) * 271947667 % mod;
        long long q = (x - y + mod) * ((mod + 1) / 2) % mod;
        total += fifth(p) + fifth(q);
        long long next = prev * e % (mod - 1);
        prev = e;
        e = next;
    }
    return total % mod;
}

int main() {
    std::cout << solve(1618034) << '\n';
}
