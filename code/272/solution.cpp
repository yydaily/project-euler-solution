#include <iostream>
#include <vector>

constexpr long long LIMIT = 100000000000L;
constexpr int BOUND = (int) (LIMIT / (7 * 9 * 13 * 19));
constexpr int CAP = BOUND / 31;
int primes[BOUND / 3 + 1];
long long prefix[BOUND / 3 + 2];
int size = 0;

int upperBound(int lo, long long value) {
    int hi = size;
    while (lo < hi) {
        int mid = (lo + hi) / 2;
        if (primes[mid] <= value) lo = mid + 1;
        else hi = mid;
    }
    return lo;
}

long long search(int start, int remaining, long long budget, const std::vector<long long>& sums) {
    long long total = 0;
    for (int i = start; i + remaining <= size; ++i) {
        long long p = primes[i], minimum = p;
        for (int j = 1; j < remaining && minimum <= budget; ++j) minimum *= p;
        if (minimum > budget) break;
        if (remaining == 1 && p * p > budget) {
            // Larger primes occur only once. Sum equal quotients in blocks.
            while (i < size && primes[i] <= budget) {
                int q = (int) (budget / primes[i]);
                int end = upperBound(i, budget / q);
                total += (prefix[end] - prefix[i]) * sums[q];
                i = end;
            }
            break;
        }
        for (long long power = p; power <= budget; power *= p) {
            long long q = budget / power;
            total += power * (remaining == 1 ? sums[(int) q] : search(i + 1, remaining - 1, q, sums));
        }
    }
    return total;
}

int main() {
    std::vector<bool> composite(BOUND + 1);
    std::vector<bool> blocked(CAP + 1);
    for (int p = 2; p * p <= BOUND; ++p) {
        if (!composite[p]) {
            for (int j = p * p; j <= BOUND; j += p) composite[j] = true;
        }
    }
    for (int p = 7; p <= BOUND; p += 3) {
        if (composite[p]) continue;
        primes[size] = p;
        prefix[size + 1] = prefix[size] + p;
        ++size;
        for (int j = p; j <= CAP; j += p) blocked[j] = true;
    }

    // With 9 already selected, extra powers of 3 are unrestricted.
    std::vector<long long> plain(CAP + 1);
    std::vector<long long> withNine(CAP + 1);
    for (int i = 1; i <= CAP; ++i) {
        long long value = blocked[i] ? 0 : i;
        withNine[i] = withNine[i - 1] + value;
        plain[i] = plain[i - 1] + (i % 9 == 0 ? 0 : value);
    }
    std::cout << search(0, 5, LIMIT, plain) + 9 * search(0, 4, LIMIT / 9, withNine) << '\n';
}
