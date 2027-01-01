#include <iostream>
#include <vector>
using Int = long long;
constexpr Int mod = 1001961001;
constexpr Int inv4 = 751470751, inv30 = 968562301, inv24 = 960212626;

Int cubes(Int t) {
    Int u = t*(t+1) % mod;
    return u*u % mod * inv4 % mod;
}

Int fourths(Int t) {
    Int u = t*(t+1) % mod;
    return u*(2*t+1) % mod * (3*u-1) % mod * inv30 % mod;
}

Int sevenths(Int t) {
    Int u = t*(t+1) % mod, square = u*u % mod;
    return square * ((3*square-4*u+2) % mod) % mod * inv24 % mod;
}

Int solve(int n) {
    int split = 1;
    while ((Int)split*split*split < n) ++split;
    int bound = n / split;
    std::vector<Int> prefix(bound+1), large(split);
    for (int d = 1; d <= bound; ++d) prefix[d] = d;
    for (int p = 2; p <= bound; ++p) {
        if (prefix[p] != p) continue;
        for (int d = p; d <= bound; d += p) prefix[d] -= prefix[d]/p;
    }
    for (int d = 1; d <= bound; ++d) {
        int weight = d%2 ? 1 : (d%4 == 0 ? 16 : 0);
        Int term = prefix[d]*d % mod * d % mod * d % mod;
        prefix[d] = (prefix[d-1] + weight*term) % mod;
    }

    // large[k] stores the same prefix at floor(n/k).
    for (int k = split-1; k >= 1; --k) {
        int x = n/k;
        Int value = (fourths(x) - 8*fourths(x/2)) % mod;
        Int coeff = 31*64;
        for (int y = x/4; y; y /= 2) {
            value = (value + coeff*fourths(y)) % mod;
            coeff = coeff*8 % mod;
        }
        Int prev = 1;
        for (int left = 2; left <= x; ) {
            int q = x/left, right = x/q;
            Int power = cubes(right);
            Int subtotal = q <= bound ? prefix[q] : large[k*left];
            value = (value - (power-prev)*subtotal) % mod;
            left = right+1;
            prev = power;
        }
        large[k] = value;
    }

    Int total = 0, prev = 0;
    for (int left = 1; left <= n; ) {
        int q = n/left, right = n/q;
        Int power = sevenths(right);
        Int subtotal = q <= bound ? prefix[q] : large[left];
        total = (total + (power-prev)*subtotal) % mod;
        left = right+1;
        prev = power;
    }
    return (total+mod) % mod;
}

int main() {
    std::cout << solve(12345678) << '\n';
}
