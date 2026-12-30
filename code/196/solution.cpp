#include <algorithm>
#include <cmath>
#include <iostream>
#include <vector>

long long first(int row) {
    return 1LL * row * (row - 1) / 2 + 1;
}

std::vector<int> sieve(int limit) {
    std::vector<bool> composite(limit + 1);
    std::vector<int> primes;
    for (int p = 2; p <= limit; ++p) {
        if (composite[p]) continue;
        primes.push_back(p);
        if (p <= limit / p) {
            for (int i = p * p; i <= limit; i += p) composite[i] = true;
        }
    }
    return primes;
}

long long rowSum(int n, const std::vector<int>& primes) {
    // A triplet touching row n can span at most rows n-2 through n+2.
    long long low = first(std::max(1, n - 2)) | 1, high = first(n + 3);
    std::vector<unsigned char> prime((high - low + 1) / 2, 1);
    if (low == 1) prime[0] = 0;
    for (long long p : primes) {
        if (p == 2) continue;
        if (p * p >= high) break;
        long long start = std::max(p * p, (low + p - 1) / p * p);
        if (start % 2 == 0) start += p;
        for (long long v = start; v < high; v += 2 * p) prime[(v - low) / 2] = 0;
    }

    // Each entry represents low + 2*i. Handle the only even prime separately.
    auto isPrime = [&](long long value) {
        return value == 2 || (value % 2 && prime[(value - low) / 2]);
    };
    auto isCentre = [&](int row, int col) {
        if (!isPrime(first(row) + col)) return false;
        int count = 0;
        for (int r = row - 1; r <= row + 1; ++r) {
            long long base = first(r);
            for (int c = std::max(0, col - 1); c <= std::min(r - 1, col + 1); ++c) {
                count += isPrime(base + c);
            }
        }
        return count >= 3;  // The centre itself and two prime neighbours.
    };

    long long total = 0;
    for (int col = 0; col < n; ++col) {
        long long value = first(n) + col;
        if (!isPrime(value)) continue;
        bool member = false;
        for (int r = n - 1; r <= n + 1 && !member; ++r) {
            for (int c = std::max(0, col - 1); c <= std::min(r - 1, col + 1); ++c) {
                if (isCentre(r, c)) {
                    member = true;
                    break;
                }
            }
        }
        if (member) total += value;
    }
    return total;
}

int main() {
    auto primes = sieve(static_cast<int>(std::sqrt(first(7208785 + 3) - 1)));
    std::cout << rowSum(5678027, primes) + rowSum(7208785, primes) << '\n';
}
