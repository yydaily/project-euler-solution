#include <iostream>
#include <vector>
using Int = long long;

Int power(Int a, int b, Int m) {
    Int y = 1;
    while (b) {
        if (b & 1) y = (__int128)y * a % m;
        a = (__int128)a * a % m;
        b >>= 1;
    }
    return y;
}

Int solve(int a, int n) {
    std::vector<bool> composite(n + 1);
    for (int i = 2; i * i <= n; ++i)
        if (!composite[i])
            for (int j = i*i; j <= n; j += i) composite[j] = true;

    Int result = 1;
    for (int p = 2; p <= (n+1)/2; ++p) {
        if (composite[p]) continue;
        int e = 0;
        for (int u = n/p; u; u /= p) e += u;
        int v = 1;
        if (p == 2) {
            for (Int u = (a % 4 == 1 ? a - 1 : a + 1)/2; u % 2 == 0; u /= 2) ++v;
        } else {
            for (Int m = (Int)p*p; v < e && power(a, p-1, m) == 1; m *= p) {
                if (++v == e) break;
            }
        }
        int k = e > v ? e - v : 0;
        if (p == 2 && e >= 2 && a % 4 == 3 && k == 0) k = 1;

        // Only larger exponents from other primes can affect the lcm.
        Int step = p;
        for (int i = 0; i < k && step <= n; ++i) step *= p;
        if (p != 2) step *= 2;
        for (Int r = step + 1; r <= n; r += step) {
            if (composite[r]) continue;
            int u = r - 1, t = 0;
            while (u % p == 0) u /= p;
            for (Int x = power(a, u, r); x != 1; x = power(x, p, r)) ++t;
            if (t > k) k = t;
        }
        result = result * power(p, k, a) % a;
    }
    return result;
}

int main() {
    std::cout << solve(1000000007, 10000000) << '\n';
}
