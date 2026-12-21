#include <iostream>
#include <vector>

constexpr long long MOD = 1000062031;

long long power(long long a, long long e) {
    long long v = 1;
    while (e > 0) {
        if (e%2) v = v*a%MOD;
        a = a*a%MOD;
        e /= 2;
    }
    return v;
}

long long solve(long long t, int r) {
    // The binomial coefficients occupy disjoint blocks for t >= r.
    std::vector<long long> row(r+1);
    row[0] = 1;
    for (int i = 1; i <= r; ++i) {
        for (int j = i; j >= 1; --j) row[j] += row[j-1];
    }
    long long ans = 1, factor = 1, previous = r*t+1;
    for (int j = r; j >= 0; --j) {
        for (int k = r; k >= 0; --k) {
            if (((row[j] >> k) & 1) == 0) continue;
            long long pos = j*t+k;
            if (previous > pos+1) ans = ans*power(factor, previous-pos-1)%MOD;
            factor = (3+5*factor)%MOD;
            previous = pos;
        }
    }
    return ans;
}

int main() {
    std::cout << solve(100000000000031, 62) << '\n';
}
