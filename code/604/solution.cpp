#include <iostream>
#include <vector>
#include <stdexcept>

long long solve(long long n) {
    const int limit = 2200000;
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
            // An unpaired step can use a balanced vector of odd sum.
            if (extra%2 == 1 && s%2 == 0 && budget%s < 2)
                throw std::runtime_error("balance not certified");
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
