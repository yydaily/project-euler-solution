#include <iostream>
#include <vector>

const long long MOD = 1000000087;

long long solve(int n) {
    std::vector<int> num(n+1, 1), den(n+1, 1);
    std::vector<bool> seen(n+1);


    for (int p = 2; p <= n; ++p) {
        if (seen[p]) continue;
        long long factor = 1;
        for (int i = p; i <= n; i += p) {
            seen[i] = true;
            den[i] = (int)(den[i] * factor % MOD);
            for (int j = i; j % p == 0; j /= p) factor += 2;
            num[i] = (int)(num[i] * factor % MOD);
        }
    }
    long long product = 1, denominator = 1, total = 0;
    for (int i = 2; i <= n; ++i) {
        product = product * num[i] % MOD;
        denominator = denominator * den[i] % MOD;
        total = (total * den[i] + product) % MOD;
    }
    // The modulus is prime; invert the common denominator just once.
    for (long long e = MOD-2; e > 0; e /= 2) {
        if (e % 2 == 1) total = total * denominator % MOD;
        denominator = denominator * denominator % MOD;
    }
    return total;
}

int main() {
    std::cout << solve(10000000) << '\n';
}
