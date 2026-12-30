#include <iostream>
#include <cmath>
#include <vector>
#include <set>
#include <unordered_map>

void toggle(std::set<int>& row, int p) {
    if (!row.erase(p)) row.insert(p);
}

long long solve(int a, int b) {
    std::vector<int> factor(b+1);
    int rank = 0;
    bool covered = true;
    for (int p = 2; p <= b; ++p) {
        if (factor[p] != 0) continue;
        for (int j = p; j <= b; j += p) factor[j] = p;
        int lo = (a-1)/p, hi = b/p;
        if (hi <= lo) continue;
        ++rank;
        if (p <= hi) {
            int t = (int)std::sqrt(hi);
            if (t*t <= lo) covered = false;
        }
    }

    // Small primes have singleton rows. Each larger prime adds its own pivot.
    if (covered) {
        long long ways = 1, base = 2;
        for (int e = b-a+1-rank; e > 0; e /= 2) {
            if (e%2 == 1) ways = ways*base % 1000000007;
            base = base*base % 1000000007;
        }
        return ways-1;
    }

    std::unordered_map<int, std::set<int>> basis;
    long long ways = 1;
    for (int i = a; i <= b; ++i) {
        std::set<int> row;
        for (int x = i; x > 1; x /= factor[x]) toggle(row, factor[x]);
        while (!row.empty()) {
            int p = *row.rbegin();
            if (!basis.count(p)) {
                basis[p] = row;
                break;
            }
            for (int q : basis[p]) toggle(row, q);
        }
        if (row.empty()) ways = 2*ways % 1000000007;
    }
    return ways-1;
}

int main() {
    std::cout << solve(1000000, 1234567) << '\n';
}
