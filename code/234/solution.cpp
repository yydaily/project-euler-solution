#include <algorithm>
#include <cmath>
#include <iostream>
#include <vector>

// Sum multiples of d in (low, high].
long long multiples(long long d, long long low, long long high) {
    long long first = low / d + 1;
    long long last = high / d;
    return d * ((first + last) * (last - first + 1) / 2);
}

long long solve(long long limit) {
    // Bertrand's postulate guarantees a prime beyond sqrt(limit) in this sieve.
    int bound = 2 * static_cast<int>(std::sqrt(limit));
    std::vector<bool> composite(bound + 1);
    for (int p = 2; p * p <= bound; ++p) {
        if (composite[p]) continue;
        for (int j = p * p; j <= bound; j += p) composite[j] = true;
    }

    long long total = 0, p = 2;
    for (long long q = 3; q <= bound; q += 2) {
        if (composite[q]) continue;
        long long low = p * p;
        long long high = std::min(limit, q * q - 1);
        total += multiples(p, low, high) + multiples(q, low, high);
        if (p * q <= high) total -= 2 * p * q;
        if (q * q > limit) break;
        p = q;
    }
    return total;
}

int main() {
    std::cout << solve(999'966'663'333LL) << '\n';
}
