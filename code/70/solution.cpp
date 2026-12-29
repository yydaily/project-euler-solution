#include <iostream>
#include <vector>

bool sameDigits(int a, int b) {
    int counts[10]{};
    for (; a; a /= 10)
        ++counts[a % 10];
    for (; b; b /= 10)
        --counts[b % 10];
    for (int count : counts)
        if (count != 0)
            return false;
    return true;
}

int main() {
    constexpr int limit = 9999999;
    constexpr int cutoff = 215; // 215^3 <= limit < 216^3.
    constexpr int maxPrime = limit / (cutoff + 1);
    std::vector<bool> composite(maxPrime + 1);
    std::vector<int> primes;
    for (int p = 2; p <= maxPrime; ++p) {
        if (composite[p])
            continue;
        if (p > cutoff)
            primes.push_back(p);
        for (int j = p * p; j <= maxPrime; j += p)
            composite[j] = true;
    }

    // A factor <= 215 forces n/phi(n) >= 215/214. Require a strict improvement.
    long long best = cutoff, bestPhi = cutoff - 1;
    int high = 0;
    int count = static_cast<int>(primes.size());
    for (int i = count - 1; i >= 0; --i) {
        int p = primes[i];
        if (p * p > limit)
            continue;
        if (p * bestPhi >= (p - 1) * best)
            break;
        // As p decreases, the largest feasible q never decreases.
        while (high < count && p * primes[high] <= limit)
            ++high;
        for (int j = high - 1; j > i; --j) {
            int q = primes[j];
            int n = p * q;
            int phi = (p - 1) * (q - 1);
            if (n * bestPhi >= best * phi)
                break;  // Smaller q only increases the ratio.
            if ((n - phi) % 9 != 0)
                continue;
            if (sameDigits(n, phi)) {
                best = n;
                bestPhi = phi;
                break;
            }
        }
    }
    if (best == cutoff)
        return 1;
    std::cout << best << '\n';
}
