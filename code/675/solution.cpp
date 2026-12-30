#include <algorithm>
#include <cmath>
#include <iostream>
#include <vector>

const long long MOD = 1000000087;

long long solve(int n) {
    int root = (int)std::sqrt(n);
    std::vector<int> factor(root+1, 1);
    for (int p = 2; p <= root; ++p)
        if (factor[p] != 0)
            for (int j = p*p; j <= root; j += p) factor[j] = 0;

    int size = std::max(8192, root);
    std::vector<int> num(size), den(size), rest(size);
    long long product = 1, denominator = 1, total = 0;
    for (int start = 2; start <= n; start += size) {
        int length = std::min(size, n+1-start);
        for (int k = 0; k < length; ++k) {
            num[k] = den[k] = 1;
            rest[k] = start+k;
        }
        for (int p = 2; p <= root; ++p) {
            long long weight = factor[p];
            if (weight == 0) continue;
            for (int k = (p-start%p)%p; k < length; k += p) {
                den[k] = (int)(den[k]*weight%MOD);
                int x = rest[k]/p;
                weight += 2;
                while (x%p == 0) {
                    x /= p;
                    weight += 2;
                }
                rest[k] = x;
                num[k] = (int)(num[k]*weight%MOD);
            }
            factor[p] = (int)weight;
        }
        for (int k = 0; k < length; ++k) {
            long long a = num[k], b = den[k];
            if (rest[k] > 1) {
                // The remaining prime exceeds sqrt(n), so its square never occurs.
                int weight = 1+2*((start+k)/rest[k]);
                a = a*weight%MOD;
                b = b*(weight-2)%MOD;
            }
            product = product*a%MOD;
            denominator = denominator*b%MOD;
            total = (total*b+product)%MOD;
        }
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
