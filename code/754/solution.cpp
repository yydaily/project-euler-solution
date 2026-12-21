#include <iostream>
#include <vector>

const long long MOD = 1000000007;

long long power(long long x, long long e) {
    long long result = 1;
    for (; e > 0; e /= 2) {
        if (e % 2 == 1) result = result * x % MOD;
        x = x * x % MOD;
    }
    return result;
}

long long solve(int n) {
    std::vector<signed char> mu(n+1, 2);
    // 2 marks unvisited entries.
    mu[1] = 1;
    for (int p = 2; p <= n; ++p) {
        if (mu[p] != 2) continue;
        for (int j = p; j <= n; j += p)
            mu[j] = (mu[j] == 2 ? -1 : -mu[j]);
        if ((long long)p*p <= n)
            for (int j = p*p; j <= n; j += p*p) mu[j] = 0;
    }

    long long top = 1, bottom = 1, factorial = 1, h = 1;
    int k = 1;
    for (int right = n; right > 0; ) {
        int q = n / right, left = n / (q+1);
        long long pos = 1, neg = 1;
        int balance = 0;
        for (int d = left+1; d <= right; ++d) {
            if (mu[d] == 1) {
                pos = pos * d % MOD;
                ++balance;
            } else if (mu[d] == -1) {
                neg = neg * d % MOD;
                --balance;
            }
        }
        while (k < q) {
            factorial = factorial * k % MOD;
            h = h * factorial % MOD;
            ++k;
        }
        long long e = (long long)q * (q-1) / 2;
        top = top * power(pos, e) % MOD;
        bottom = bottom * power(neg, e) % MOD;
        if (balance > 0) top = top * power(h, balance) % MOD;
        if (balance < 0) bottom = bottom * power(h, -balance) % MOD;
        right = left;
    }
    return top * power(bottom, MOD-2) % MOD;
}

int main() {
    std::cout << solve(100000000) << '\n';
}
