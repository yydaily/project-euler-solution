#include <iostream>
#include <vector>
#include <unordered_map>

std::unordered_map<long long, long long> memo;

long long solve(long long n) {
    if (memo.count(n)) return memo.at(n);
    long long odds = (n+1)/2, total = odds*odds;
    // Remove odd multipliers greater than one, grouped by floor(n/d).
    for (long long d = 3; d <= n; ) {
        long long q = n/d, last = n/q;
        long long count = (last-d)/2+1;
        total -= count*solve(q);
        d += 2*count;
    }
    memo[n] = total;
    return total;
}

int main() {
    std::cout << solve(500000000) << '\n';
}
