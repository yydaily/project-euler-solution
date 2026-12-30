#include <iostream>
#include <vector>

const long long MOD = 1000000007;

long long numerator(long long n, int k, int b, long long power, int used) {
    if (used == k || power >= n) {
        long long product = 1;
        for (int i = 1; i <= k; ++i)
            product = product*((n+i)%MOD)%MOD;
        return product;
    }
    long long next = power*b;
    return (numerator(n, k, b, next, used+1)
            - numerator(n-power-1, k, b, next, used+1))%MOD;
}

long long count(long long n, int k, int b) {
    std::vector<long long> caps(k+1), inv(k+2);
    long long left = n, power = b;
    int m = 0;
    while (m < k && power < n) {
        caps[m++] = power+1;
        left -= power;
        power *= b;
    }
    inv[1] = 1;
    for (int j = 2; j <= k; ++j) inv[j] = MOD-MOD/j*inv[MOD%j]%MOD;
    if (left < 0) {
        long long value = numerator(n, k, b, b, 0)+MOD;
        for (int j = 1; j <= k; ++j) value = value*inv[j]%MOD;
        return value%MOD;
    }

    // Each effective bound removes one degree from the target.
    int r = k-m;
    caps[m] = left+r;
    std::vector<long long> coeff(r+1), row(r+2);
    coeff[0] = 1;
    for (int i = 0; i <= m; ++i) {
        int offset = i < m ? 1 : 0;
        row[0] = 1;
        for (int j = 1; j <= r+offset; ++j)
            row[j] = row[j-1]*((caps[i]-j+1)%MOD)%MOD*inv[j]%MOD;
        for (int j = r; j >= 0; --j) {
            long long sum = 0;
            for (int h = 0; h <= j; ++h)
                sum = (sum+coeff[j-h]*row[h+offset])%MOD;
            coeff[j] = sum;
        }
    }
    return coeff[r];
}

long long solve() {
    long long total = 0, n = 1;
    for (int k = 1; k <= 15; ++k) {
        n *= 10;
        if (k >= 10) total += count(n, k, k);
    }
    return total%MOD;
}

int main() {
    std::cout << solve() << '\n';
}
