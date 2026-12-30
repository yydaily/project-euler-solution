#include <iostream>
#include <vector>

long long triangle(long long x) {
    x %= 999999017;
    return x * (x + 1) / 2 % 999999017;
}

int main() {
    long long n = 99999999019L, mod = 999999017;
    int limit = 2000000;
    std::vector<int> small(limit + 1);
    for (int i = 1; i <= limit; i++) small[i] = i;
    for (int p = 2; p <= limit; p++)
        if (small[p] == p)
            for (int j = p; j <= limit; j += p) small[j] -= small[j] / p;
    for (int i = 1; i <= limit; i++)
        small[i] = (int) ((small[i - 1] + (long long) i * small[i]) % mod);

    int last = (int) (n / (limit + 1));
    std::vector<int> large(last + 1);
    long long total = n;
    for (int i = last; i >= 1; i--) {
        long long x = n / i, y = x % mod;
        // (mod+1)/6 is the inverse of 6 for this modulus.
        long long value = y * (y + 1) % mod * (2 * y + 1) % mod * ((mod + 1) / 6) % mod;
        // Combine both sides of the hyperbola using a single quotient.
        value -= triangle(x);
        int d = 2;
        for (; (long long) d * d <= x; ++d) {
            long long q = x / d;
            long long sub = q <= limit ? small[(int) q] : large[i * d];
            value -= (d * sub + triangle(q) * (small[d] - small[d - 1])) % mod;
        }
        value += triangle(d - 1) * small[d - 1] % mod;
        large[i] = (int) ((value % mod + mod) % mod);
        total += large[i];
    }
    for (int j = 1; j <= limit; j++)
        total += (n / j - last) % mod * (small[j] - small[j - 1]) % mod;
    std::cout << ((total % mod + mod) % mod * ((mod + 1) / 2) % mod) << '\n';
}
