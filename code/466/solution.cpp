#include <algorithm>
#include <iostream>
#include <map>
#include <numeric>
#include <unordered_map>
#include <vector>

using Terms = std::unordered_map<long long, long long>;

long long avoid(long long limit, const std::vector<int>& single, int start) {
    long long result = limit;
    for (int i = start; i < (int)single.size() && single[i] <= limit; i++)
        result -= avoid(limit/single[i], single, i+1);
    return result;
}

long long count(long long n, const std::vector<int>& divisors) {
    std::vector<int> single;
    Terms coeff{{1, 1}};
    for (int d : divisors) {
        bool shared = false;
        for (int x : divisors)
            if (d != x && std::gcd(d, x) > 1) shared = true;
        if (!shared) {
            single.push_back(d);
            continue;
        }

        Terms change;
        for (auto [k, c] : coeff) {
            long long m = k/std::gcd(k, d)*d;
            if (m <= n) change[m] -= c;
        }
        for (auto [m, c] : change)
            if ((coeff[m] += c) == 0) coeff.erase(m);
    }
    std::sort(single.begin(), single.end());
    long long result = 0;
    for (auto [k, c] : coeff) result += c*avoid(n/k, single, 0);
    return result;
}

long long solve(int rows, long long n) {
    std::map<std::vector<int>, long long> cache;
    long long total = 0;
    for (int i = 1; i <= rows; i++) {
        // Only the last row containing each product counts it.
        std::vector<bool> used(rows+1);
        for (int j = i+1; j <= rows; j++) used[j/std::gcd(i, j)] = true;
        std::vector<int> keep;
        for (int d = 2; d <= rows; d++) {
            if (!used[d]) continue;
            keep.push_back(d);
            for (int k = d+d; k <= rows; k += d) used[k] = false;
        }
        if (!cache.count(keep)) cache[keep] = count(n, keep);
        total += cache[keep];
    }
    return total;
}

int main() {
    std::cout << solve(64, 10000000000000000LL) << '\n';
}
