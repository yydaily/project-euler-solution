#include <iostream>
#include <vector>
#include <iomanip>

const long long MOD = 1000000007;

long long power(long long x, long long e, long long p) {
    long long y = 1;
    for (; e > 0; e /= 2) {
        if (e % 2 == 1) y = y*x % p;
        x = x*x % p;
    }
    return y;
}

void transform(std::vector<long long>& a, long long p, bool inverse) {
    int n = (int)a.size();
    for (int i = 1, j = 0; i < n; ++i) {
        int bit = n/2;
        while ((j & bit) != 0) {
            j ^= bit;
            bit /= 2;
        }
        j ^= bit;
        if (i < j) {
            long long tmp = a[i];
            a[i] = a[j];
            a[j] = tmp;
        }
    }
    for (int h = 1; h < n; h *= 2) {
        long long e = (p-1)/(2*h);
        long long root = power(3, inverse ? p-1-e : e, p);
        for (int i = 0; i < n; i += 2*h) {
            long long w = 1;
            for (int j = i; j < i+h; ++j) {
                long long x = a[j], y = a[j+h]*w % p;
                a[j] = (x+y) % p;
                a[j+h] = (x-y+p) % p;
                w = w*root % p;
            }
        }
    }
}

long long solve(int k, long long n) {
    int size = 1;
    while (size <= 2*k) size *= 2;
    std::vector<long long> fact(k+1), inv(k+1);
    fact[0] = 1;
    for (int i = 1; i <= k; ++i) fact[i] = fact[i-1]*i % MOD;
    inv[k] = power(fact[k], MOD-2, MOD);
    for (int i = k; i > 0; --i) inv[i-1] = inv[i]*i % MOD;

    // Recover coefficients one mixed-radix digit at a time.
    std::vector<long long> value(k+1), lower(k+1);
    long long base = 1;
    long long primes[] = {998244353, 1004535809, 469762049};
    for (long long p : primes) {
        std::vector<long long> a(size);
        for (int i = 0; i <= k; ++i) a[i] = power(inv[i], 16, MOD) % p;
        transform(a, p, false);
        long long norm = power(size, p-2, p);
        for (int i = 0; i < size; ++i) a[i] = a[i]*a[i] % p * norm % p;
        transform(a, p, true);
        long long recip = power(base % p, p-2, p);
        for (int i = 0; i <= k; ++i) {
            long long digit = (a[i] - lower[i]%p + p) % p * recip % p;
            value[i] = (value[i] + digit*(base%MOD)) % MOD;
            if (p != primes[2]) lower[i] += digit*base;
        }
        if (p != primes[2]) base *= p;
    }
    long long mu = (power(2, n/k, MOD)-2+MOD) % MOD;
    long long total = 0;
    for (int i = 0; i <= k; ++i) {
        long long choose = fact[k]*inv[i] % MOD * inv[k-i] % MOD;
        long long ways = value[i]*power(fact[i], 16, MOD) % MOD;
        total = (total*mu + choose*ways) % MOD;
    }
    return total;
}

int main() {
    std::cout << solve(100000, 10000000000000000LL) << '\n';
}
