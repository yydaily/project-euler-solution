#include <iostream>
#include <vector>

int longestPrimeSum(int limit) {
    std::vector<bool> composite(limit);
    for (int p = 2; p * p < limit; ++p) {
        if (!composite[p]) {
            for (int m = p * p; m < limit; m += p)
                composite[m] = true;
        }
    }

    // The first k primes give the smallest possible sum of length k.
    std::vector<long long> prefix{0};
    int maxLength = 0;
    for (int p = 2; p < limit; ++p) {
        if (!composite[p]) {
            prefix.push_back(prefix.back() + p);
            if (prefix.back() < limit)
                ++maxLength;
        }
    }

    for (int length = maxLength; length > 0; --length) {
        for (std::size_t end = length; end < prefix.size(); ++end) {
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
