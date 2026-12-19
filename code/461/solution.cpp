#include <algorithm>
#include <cstdlib>
#include <iostream>
#include <stdexcept>
#include <vector>

constexpr long long PI = 3141592653589793238LL;

// Sum the exponential series with ten extra guard digits.
long long value(int k, int n) {
    __int128 term = (__int128)1000000000000000000LL * 10000000000LL, sum = 0;
    for (int i = 1; term; i++) {
        term = term*k/(n*i);
        sum += term;
    }
    return sum/10000000000LL;
}

int squares(const std::vector<long long>& v, long long total) {
    int j = v.size()-1;
    for (int i = 0; i <= j; i++) {
        while (v[i]+v[j] > total) j--;
        if (v[i]+v[j] == total) return i*i+j*j;
    }
    throw std::logic_error("missing pair");
}

int solve(int n) {
    std::vector<long long> v{0};
    while (v.back() <= PI) v.push_back(value(v.size(), n));
    int last = v.size()-1;
    // A single term above pi gives an upper bound on both pair sums.
    int size = 0;
    std::vector<int> end(last+1);
    for (int i = 0, j = last; i <= j; i++) {
        while (v[i]+v[j] > v[last]) j--;
        end[i] = j;
        if (j >= i) size += j-i+1;
    }
    std::vector<long long> sums(size);
    int pos = 0;
    for (int i = 0; i <= last; i++)
        for (int j = i; j <= end[i]; j++)
            sums[pos++] = v[i]+v[j];
    std::sort(sums.begin(), sums.end());

    long long best = PI, left = 0, right = 0;
    for (int i = 0, j = size-1; i <= j; ) {
        long long diff = sums[i]+sums[j]-PI;
        if (std::abs(diff) < best) {
            best = std::abs(diff);
            left = sums[i];
            right = sums[j];
        }
        if (diff < 0) i++;
        else j--;
    }
    return squares(v, left)+squares(v, right);
}

int main() {
    std::cout << solve(10000) << '\n';
}
