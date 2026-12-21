#include <iostream>
#include <algorithm>
#include <iomanip>
const long long mod = 1000000000;

// Return the smallest integer above gap/sqrt(d), capped at coins+1.
long long price(long long gap, long long coins, long long d) {
    if (gap > 1001*coins) return coins+1;
    long long lo = 0, hi = coins+1;
    while (hi-lo > 1) {
        long long mid = (lo+hi)/2;
        if (mid*mid*d < gap*gap) lo = mid;
        else hi = mid;
    }
    return hi;
}

long long treasure(long long n, long long coins, long long d) {
    long long s = std::min(n, 2*coins+2);
    long long pairs = s/2;
    long long total = coins*s - pairs*(pairs-1) - (s%2)*pairs;
    long long keep = 0;
    while (s < n) {
        long long gap = s-2*coins;
        long long votes, cost;
        while (true) {
            cost = price(gap, coins, d);
            votes = (s-gap+1)/2;
            if (votes <= coins/cost) break;
            gap = s - 2*(coins/cost);
        }
        long long lost = std::min(gap-1, n-s);
        long long a = lost, b = lost+1;
        if (a%2 == 0) a /= 2;
        else b /= 2;
        total = (total + lost%mod*keep + a%mod*(b%mod)) % mod;
        s += gap;
        if (s <= n) {
            keep = coins-votes*cost;
            total += keep;
        }
    }
    return total % mod;
}

long long solve() {
    long long total = 0;
    for (long long c = 10; c <= 1000000; c *= 10)
        total += treasure(10000000000000000LL, c+1, c+1);
    return total % mod;
}

int main() {
    std::cout << std::setw(9) << std::setfill('0') << solve() << '\n';
}
