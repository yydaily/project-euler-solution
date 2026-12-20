#include <iostream>
#include <vector>
#include <cmath>

long long solve(long long n) {
    const long long mod = 1000000007;
    int r = (int) std::sqrt(n);
    int size = r + (int) (n / (r + 1));
    std::vector<long long> ways(size + 1), lengths(size + 1);
    for (long long d = r; d >= 2; --d) {
        int first = (int) (d * d <= r ? d * d : size + 1 - n / (d * d));
        for (int i = first; i <= size; ++i) {
            long long x = i <= r ? i : n / (size + 1 - i);
            long long y = x / d;
            int j = (int) (y <= r ? y : size + 1 - n / y);
            long long single = y - d + 1;
            ways[i] += single + ways[j];
            lengths[i] += 2 * single + ways[j] + lengths[j];
        }
    }
    long long k = n % mod;
    long long result = k * k + ways[size] % mod * (k + 1) - lengths[size];
    return (result % mod + mod) % mod;
}

int main() {
    std::cout << solve(10000000000LL) << '\n';
}
