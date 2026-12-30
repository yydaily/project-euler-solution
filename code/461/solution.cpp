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

std::vector<long long> pairs(const std::vector<long long>& v, long long lo, long long hi) {
    int size = 0, n = v.size();
    std::vector<int> begin(n), end(n);
    for (int i = 0, l = n, r = n; i < n; i++) {
        while (l && v[i]+v[l-1] >= lo) l--;
        while (r && v[i]+v[r-1] > hi) r--;
        begin[i] = std::max(i, l);
        end[i] = r;
        size += std::max(0, r-begin[i]);
    }
    std::vector<long long> sums;
    sums.reserve(size);
    for (int i = 0; i < n; i++)
        for (int j = begin[i]; j < end[i]; j++)
            sums.push_back(v[i]+v[j]);
    std::sort(sums.begin(), sums.end());
    return sums;
}

int solve(int n) {
    std::vector<long long> v{0};
    while (v.back() <= PI) v.push_back(value(v.size(), n));
    long long limit = v.back(), best = limit-PI, left = 0, right = limit;
    // Only the smaller pair needs to be partitioned.
    long long step = limit/2/(1+n/160)+1;
    for (long long lo = 0; lo <= limit/2 && best; lo += step) {
        long long hi = std::min(limit/2, lo+step-1);
        auto a = pairs(v, lo, hi);
        auto b = pairs(v, PI-hi-best, PI-lo+best);
        int j = (int)b.size()-1;
        for (size_t i = 0; i < a.size() && j >= 0; ) {
            long long diff = a[i]+b[j]-PI;
            if (std::abs(diff) < best) {
                best = std::abs(diff);
                left = a[i];
                right = b[j];
            }
            if (diff < 0) i++;
            else j--;
        }
    }
    return squares(v, left)+squares(v, right);
}

int main() {
    std::cout << solve(10000) << '\n';
}
