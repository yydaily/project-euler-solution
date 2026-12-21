#include <iostream>
#include <cmath>
using I = long long;
const I MOD = 1000000007;
const int SIZE = 1 << 24;
bool composite[SIZE];
int primes[700000], countPrimes;

I squares(I k) {
    return k*(k+1) % MOD * (2*k+1) % MOD * 166666668 % MOD;
}

I visit(I n, int start, int mask) {
    I total = 0;
    if (mask != 0 && mask % 2 == 0) {
        for (int i = start; i < countPrimes; ++i) {
            I p = primes[i];
            if (p*p > n) break;
            int q = primes[i] ^ mask;
            if (q > p && !composite[q] && p*q <= n) {
                I limit = (I)std::sqrt(n / (p*q));
                total += p*q % MOD * squares(limit) % MOD;
            }
        }
    }
    for (int i = start; i < countPrimes; ++i) {
        I p = primes[i];
        if (p > 50000 || p*p*p > n) break;
        total += p * visit(n/p, i+1, mask ^ primes[i]) % MOD;
    }
    return total % MOD;
}

I solve(I n) {
    int root = (int)std::sqrt(n);
    countPrimes = 0;
    for (int p = 2; p < SIZE; ++p) {
        if (composite[p]) continue;
        if (p <= root) primes[countPrimes++] = p;
        if ((I)p*p < SIZE)
            for (int j = p*p; j < SIZE; j += p) composite[j] = true;
    }
    return (squares(root) + visit(n, 0, 0)) % MOD;
}

int main() {
    std::cout << solve(100000000000000) << '\n';
}
