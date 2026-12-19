#include <iostream>
#include <vector>

int main() {
    int limit = 2000, block = 1 << 15;
    int mod = 987898789, period = mod - 1;
    std::vector<int> low(block + 2);
    low[1] = 1;
    for (int i = 2; i <= block + 1; i++)
        low[i] = (int) ((10LL * low[i - 1] + low[i - 2]) % mod);

    // At multiples of block store U_n and U_(n+1).
    std::vector<int> high(period / block + 1);
    std::vector<int> next(period / block + 1);
    next[0] = 1;
    for (int i = 1; i <= period / block; i++) {
        long long a = high[i - 1], b = next[i - 1];
        high[i] = (int) ((a * low[block - 1] + b * low[block]) % mod);
        next[i] = (int) ((a * low[block] + b * low[block + 1]) % mod);
    }

    std::vector<int> ways(limit + 1);
    int mixed = limit * limit;
    for (int d = limit; d >= 1; d--) {
        int odd = (limit / d + 1) / 2;
        ways[d] = odd * odd;
        for (int j = 3 * d; j <= limit; j += 2 * d) ways[d] -= ways[j];
        mixed -= ways[d];
    }
    long long total = (long long) mixed * (10 * ((limit + 1) / 2) + limit / 2);
    for (int c = 1; c <= limit; c++) {
        long long power = 1;
        for (int d = 1; d <= limit; d++) {
            power = power * c % period;
            int i = (int) power / block, j = (int) power % block;
            long long term = ((long long) high[i] * low[j] + (long long) next[i] * low[j + 1]) % mod;
            total += ways[d] * term % mod;
        }
    }
    std::cout << (total % mod) << '\n';
}
