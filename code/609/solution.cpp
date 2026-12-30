#include <iostream>
#include <vector>

bool isPrime(const std::vector<bool>& composite, int x) {
    return x == 2 || (x%2 == 1 && !composite[x/2]);
}

long long solve(int n) {
    // One bit per odd number. Bit zero stands for 1.
    std::vector<bool> composite(n/2+1);
    composite[0] = true;
    for (int p = 3; p*p <= n; p += 2)
        if (isPrime(composite, p))
            for (int i = p*p; i <= n; i += 2*p) composite[i/2] = true;

    std::vector<long long> counts(32);
    int chain[32] = {}, nonprime[32] = {};
    int first = 2, end = 3;
    while (first <= n) {
        while (end <= n && !isPrime(composite, end)) end += 2;
        int gap = (end <= n ? end : n+1)-first-1;

        // pi(x) only changes when x advances to a prime.
        for (int j = 0; ; ++j) {
            ++chain[j];
            nonprime[j] = isPrime(composite, chain[j]) ? 0 : 1;
            if (nonprime[j] != 0) break;
        }
        int k = 0;
        for (int j = 0; chain[j] != 0; ++j) {
            k += nonprime[j];
            ++counts[k];
            counts[k+1] += gap;
        }
        first = end;
        end += 2;
    }

    const long long mod = 1000000007;
    long long product = 1;
    for (long long c : counts)
        if (c > 0) product = product*(c%mod)%mod;
    return product;
}

int main() {
    std::cout << solve(100000000) << '\n';
}
