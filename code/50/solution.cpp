#include <iostream>
#include <vector>

int longestPrimeSum(int limit) {
    if (limit <= 2)
        return 0;

    std::vector<bool> composite(limit);
    for (int p = 2; p * p < limit; ++p) {
        if (!composite[p]) {
            for (int m = p * p; m < limit; m += p)
                composite[m] = true;
        }
    }

    // The first k primes give the smallest possible sum of length k.
    std::vector<long long> prefix{0};
    int p = 2;
    while (p < limit && prefix.back() < limit) {
        if (!composite[p])
            prefix.push_back(prefix.back() + p);
        ++p;
    }
    int maxLength = static_cast<int>(prefix.size()) - 1;
    if (prefix.back() >= limit)
        --maxLength;

    for (int length = maxLength; length > 0; --length) {
        for (std::size_t end = length; ; ++end) {
            // Extend the shared prefix only when the window needs another prime.
            if (end == prefix.size()) {
                while (p < limit && composite[p])
                    ++p;
                if (p == limit)
                    break;
                prefix.push_back(prefix.back() + p);
                ++p;
            }
            long long sum = prefix[end] - prefix[end - length];
            if (sum >= limit)
                break;  // Moving a fixed-length window right only increases its sum.
            if (!composite[sum])
                return static_cast<int>(sum);
        }
    }
    return 0;
}

int main() {
    std::cout << longestPrimeSum(1'000'000) << '\n';
}
