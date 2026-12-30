#include <iostream>
#include <vector>
#include <algorithm>
#include <stdexcept>

long long solve(long long n) {
    const int limit = (int)std::min(2200000LL, 2*n+2);
    std::vector<int> phi(limit+1);
    for (int i = 1; i <= limit; ++i) phi[i] = i;
    for (int p = 2; p <= limit; ++p)
        if (phi[p] == p)
            for (int j = p; j <= limit; j += p) phi[j] -= phi[j]/p;

    long long budget = 2*n, points = 1;
    for (int s = 2; s <= limit; ++s) {
        long long cost = (long long)s*phi[s];
        if (cost > budget) {
            long long extra = budget/s;
            // An odd number of steps with no slack needs an exact balance.
            // At sums 18 and 30 no three distinct paired offsets sum to zero.
            if (extra%2 == 1 && s%2 == 0 && budget%s == 0) {
                if (s%4 == 0 || extra == 1 || extra == phi[s]-1 || s == 18 || s == 30)
                    --extra;
            }
            return points + extra;
        }
        points += phi[s];
        budget -= cost;
    }
    throw std::runtime_error("increase sieve limit");
}

int main() {
    std::cout << solve(1000000000000000000LL) << '\n';
}
