#include <iostream>
#include <vector>
#include <cmath>
#include <unordered_map>

const int LIMIT = 1000000;
int prefix[LIMIT+1];
std::unordered_map<long long,long long> memo;

long long mertens(long long x) {
    if (x <= LIMIT) return prefix[(int)x];
    if (memo.count(x)) return memo[x];
    long long result = 1;
    for (long long left = 2; left <= x; ) {
        long long q = x/left, right = x/q;
        result -= (right-left+1)*mertens(q);
        left = right+1;
    }
    memo[x] = result;
    return result;
}

long long root(long long x) {
    long long r = (long long)std::sqrt(x);
    while (r*r > x) --r;
    while ((r+1)*(r+1) <= x) ++r;
    return r;
}

long long solve(long long bound) {
    std::vector<signed char> mu(LIMIT+1, 1);
    int positive = 0, hi = LIMIT;

    std::vector<bool> composite(LIMIT+1);
    for (int p = 2; p <= LIMIT; ++p) {
        if (composite[p]) continue;
        for (int j = p; j <= LIMIT; j += p) {
            composite[j] = true;
            mu[j] = -mu[j];
        }
        if (p <= LIMIT/p)
            for (int j = p*p; j <= LIMIT; j += p*p) mu[j] = 0;
    }
    for (int i = 1; i <= LIMIT; ++i) {
        prefix[i] = prefix[i-1]+mu[i];
        if (mu[i] == 1) positive++;
    }
    long long total = 0;
    for (long long a = 1; a*a*a <= bound; ++a) {
        long long x = root(bound/(a*a*a));
        if (x <= LIMIT) {
            // The requested upper bounds decrease with a.
            while (hi > x) if (mu[hi--] == 1) positive--;
            total += positive;
        } else {
            long long free = 0;
            for (int d = 1; d*d <= x; ++d) free += mu[d]*(x/(d*d));
            total += (free+mertens(x))/2;
        }
    }
    return total;
}

int main() {
    std::cout << solve(1000000000000000000LL) << '\n';
}
