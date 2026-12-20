#include <iostream>
#include <vector>
#include <bitset>

using Poly = std::bitset<400>;  // Products have degree below 2*199.
const long long MOD = 1000000007;

int degree(const Poly &a) {
    for (int i = (int)a.size()-1; i >= 0; --i) if (a[i]) return i;
    return -1;
}

Poly remainder(Poly a, Poly b) {
    int d = degree(b);
    for (int i = degree(a); i >= d; --i)
        if (a[i]) a ^= b << (i-d);
    return a;
}

Poly multiply(Poly a, Poly b, Poly modulus) {
    Poly product = 0;
    for (int i = degree(b); i >= 0; --i)
        if (b[i]) product ^= a << i;
    return remainder(product, modulus);
}

long long solve(int w, int n) {
    Poly prev = 0, modulus = 1;
    long long u = 1, v = 1, ans = 0;
    for (int i = 0; i < w; ++i) {
        Poly next = (modulus << 1) ^ modulus ^ prev;
        prev = modulus;
        modulus = next;
        v = 2*v % MOD;
    }

    // Store (P_h, P_{h+1}) for heights F_0 and F_1.
    Poly a = 0, b = 1, c = b, d = remainder(2, modulus);
    for (int i = 0; i < n; ++i) {
        Poly x = modulus, y = d;
        while (y.any()) {
            Poly r = remainder(x, y);
            x = y;
            y = r;
        }
        long long ways = v;
        for (int j = degree(x); j > 0; --j) ways = ways*((MOD+1)/2) % MOD;
        ans = (ans+ways) % MOD;

        Poly lower = b ^ (a << 1);
        Poly p = multiply(a, d, modulus) ^ multiply(lower, c, modulus);
        Poly q = multiply(b, d, modulus) ^ multiply(a, c, modulus);
        a = c;
        b = d;
        c = p;
        d = q;
        long long next = u*v % MOD;
        u = v;
        v = next;
    }
    return ans;
}

int main() {
    std::cout << solve(199, 199) << '\n';
}
