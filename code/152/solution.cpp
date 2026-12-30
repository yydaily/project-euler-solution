#include <algorithm>
#include <iostream>
#include <numeric>
#include <unordered_map>
#include <vector>

using i64 = long long;

std::vector<i64> subset_sums(const std::vector<i64>& values) {
    std::vector<i64> sums{0};
    for (i64 value : values) {
        int size = sums.size();
        for (int i = 0; i < size; ++i) sums.push_back(sums[i] + value);
    }
    return sums;
}

std::vector<int> candidates(int limit) {
    std::vector<bool> keep(limit + 1, true);
    for (int p = 2; p <= limit; ++p) {
        bool prime = true;
        for (int d = 2; d * d <= p; ++d) {
            if (p % d == 0) prime = false;
        }
        if (!prime) continue;
        int q = p;
        while (q * p <= limit) q *= p;
        // Inspect only the highest remaining power of p, with at most 13 multiples.
        for (; q >= 6; q /= p) {
            std::vector<int> group;
            std::vector<i64> residues;
            for (int d = q; d <= limit; d += q) {
                if (!keep[d]) continue;
                group.push_back(d);
                int u = d / q, inv = 1;
                while (u * u * inv % (p * p) != 1) ++inv;
                residues.push_back(inv);
            }
            auto sums = subset_sums(residues);
            unsigned possible = 0;
            for (unsigned mask = 0; mask < sums.size(); ++mask) {
                if (sums[mask] % (p * p) == 0) possible |= mask;
            }
            for (unsigned i = 0; i < group.size(); ++i) {
                if (!(possible & (1u << i))) keep[group[i]] = false;
            }
            if (possible) break;
        }
    }
    std::vector<int> numbers;
    for (int d = 2; d <= limit; ++d) {
        if (keep[d]) numbers.push_back(d);
    }
    return numbers;
}

int main() {
    auto numbers = candidates(80);
    i64 scale = 1;
    for (int d : numbers) scale = std::lcm(scale, d * d);
    std::vector<i64> values;
    for (int d : numbers) values.push_back(scale / (d * d));
    // Put two extra weights on the side that benefits from pruning.
    auto mid = std::min(values.size(), (values.size() + 1) / 2 + 2);
    i64 remaining = std::accumulate(values.begin(), values.end(), 0LL);
    std::vector<i64> needs{scale / 2};
    for (unsigned i = 0; i < mid; ++i) {
        i64 value = values[i];
        remaining -= value;
        std::vector<i64> next;
        for (i64 s : needs) {
            if (s <= remaining) next.push_back(s);
            if (s >= value) next.push_back(s - value);
        }
        needs.swap(next);
    }
    std::unordered_map<i64, int> counts;
    for (i64 s : needs) ++counts[s];
    int answer = 0;
    std::vector<i64> right(values.begin() + mid, values.end());
    for (i64 s : subset_sums(right)) {
        auto it = counts.find(s);
        if (it != counts.end()) answer += it->second;
    }
    std::cout << answer << '\n';
}
