#include <iostream>
#include <vector>

long long power(long long x, int e, long long limit) {
    long long result = 1;
    for (int i = 0; i < e; ++i) {
        if (result > limit/x) return limit+1;
        result *= x;
    }
    return result;
}

long long root(long long n, int e) {
    long long lo = 1, hi = n+1;
    while (hi-lo > 1) {
        long long mid = (lo+hi)/2;
        if (power(mid, e, n) <= n) lo = mid;
        else hi = mid;
    }
    return lo;
}

long long solve(long long n) {
    long long total = 0;
    for (int e = 2; power(2, e, n) <= n; ++e) {
        long long a = root(n, e);
        // For bases below a all possible return points fit.
        int weight = 1;
        for (long long x = a-1; x >= 2; x = root(x, e)) {
            total += (x-1)*weight;
            weight += 2;
        }
        long long slack = n-power(a, e, n);
        int levels = 0, valid = 0;
        while (true) {
            ++levels;
            if (a <= slack) ++valid;
            long long r = root(a, e);
            if (power(r, e, a) != a) break;
            a = r;
        }
        total += levels*valid;
    }
    return total;
}

int main() {
    std::cout << solve(1000000000000000000LL) << '\n';
}
