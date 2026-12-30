#include <algorithm>
#include <iostream>
#include <cmath>
#include <map>
#include <unordered_map>
#include <vector>

using namespace std;
using i64 = long long;

int gcd(int a, int b) {
    while (b != 0) {
        int r = a % b;
        a = b;
        b = r;
    }
    return a;
}

i64 inverse(i64 a, i64 d) {
    i64 r = d, x = 1, y = 0;
    while (r != 0) {
        i64 q = a / r, next = a - q * r, coeff = x - q * y;
        a = r;
        r = next;
        x = y;
        y = coeff;
    }
    return (x % d + d) % d;
}

i64 pairCount(i64 size) {
    return size * (size + 1) / 2;
}

i64 solve(int limit) {
    const i64 bound = 4LL * limit * limit;
    // Chords of equal squared length give nested radius sets.
    map<int, int> lower;
    for (int a = 1; a * a <= 8 * limit; a += 2) {
        for (int b = 1; b <= a; b += 2) {
            if (gcd(a, b) != 1)
                continue;
            int d = a * a + b * b;
            i64 z = b * inverse(a, d) % d;
            int first = (int) ((z * (d - z) - 1) / d) | 1;
            if (d * ((i64) first * first + 1) <= bound && (!lower.count(d) || first < lower[d]))
                lower[d] = first;
        }
    }

    i64 total = 0;
    unordered_map<i64, vector<int>> shared;
    for (auto [d, first] : lower) {
        int last = (int) sqrt(bound / d - 1);
        total += pairCount((last - first) / 2 + 1);
    }

    // Equal radii belong to the same interval. Keep only its first occurrences.
    unordered_map<i64, int> seen;
    for (int start = 0; start < limit; start += 2048) {
        i64 end = min(limit, start + 2048), cap = 4 * end * end;
        seen.clear();
        for (auto& [d, first] : lower) {
            if (d * ((i64) first * first + 1) > cap) continue;
            int last = (int) sqrt(cap / d - 1);
            for (i64 k = first; k <= last; k += 2) {
                i64 square = d * (k * k + 1) / 4;
                auto [it, inserted] = seen.emplace(square, d);
                if (!inserted) {
                    auto& group = shared[square];
                    if (group.empty())
                        group.push_back(it->second);
                    group.push_back(d);
                }
            }
            first = (last + 1) | 1;  // First odd parameter not yet visited.
        }
    }

    // Intersections with at least two chord lengths correct all duplicates.
    map<vector<int>, int> intersections;
    for (const auto& entry : shared) {
        const auto& group = entry.second;
        int n = group.size();
        for (int mask = 1; mask < (1 << n); ++mask) {
            if ((mask & (mask - 1)) == 0)
                continue;
            vector<int> subset;
            for (int i = 0; i < n; ++i)
                if ((mask & (1 << i)) != 0)
                    subset.push_back(group[i]);
            ++intersections[subset];
        }
    }
    for (const auto& [subset, size] : intersections)
        total += subset.size() % 2 == 1 ? pairCount(size) : -pairCount(size);
    return total;
}

int main() {
    cout << solve(100000) << '\n';
}
