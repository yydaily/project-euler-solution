#include <algorithm>
#include <iomanip>
#include <iostream>
#include <vector>

constexpr long long mod = 10'000'000'000'000'000LL;

std::vector<bool> sieve(int n) {
    std::vector<bool> prime(n + 1, true);
    prime[0] = prime[1] = false;
    for (int p = 2; p * p <= n; ++p) {
        if (!prime[p]) continue;
        for (int i = p * p; i <= n; i += p) prime[i] = false;
    }
    return prime;
}

long long solve(int limit) {
    auto prime = sieve(limit - 1);
    int total = 0;
    for (int i = 2; i < limit; ++i) {
        if (prime[i]) total += i;
    }
    std::vector<long long> ways(total / 2 + 1);
    ways[0] = 1;
    int used = 0;
    for (int p = 2; p < limit; ++p) {
        if (!prime[p]) continue;
        int half = (used + p) / 2;
        // Restore the old coefficients needed beyond the previous midpoint.
        for (int s = used / 2 + 1; s <= half; ++s) {
            ways[s] = s <= used ? ways[used - s] : 0;
        }
        for (int s = half; s >= p; --s) {
            ways[s] += ways[s - p];
            if (ways[s] >= mod) ways[s] -= mod;
        }
        used += p;
    }
    prime = sieve(total);
    long long answer = 0;
    for (int s = 2; s <= total; ++s) {
        if (prime[s]) answer = (answer + ways[std::min(s, total - s)]) % mod;
    }
    return answer;
}

int main() {
    std::cout << std::setfill('0') << std::setw(16) << solve(5000) << '\n';
}
