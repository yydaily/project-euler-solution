#include <iostream>
#include <algorithm>
#include <vector>
using Int = long long;

Int prefix(Int n, const std::vector<Int>& cube, const std::vector<Int>& sums) {
    Int total = 0;
    while (n > 1) {
        int i = std::upper_bound(cube.begin(), cube.end(), n) - cube.begin() - 1;
        n -= cube[i];
        total += sums[i] + n;
    }
    return total;
}

Int solve() {
    const Int n = 100000000000000000LL;
    Int root = 0;
    while ((root+1)*(root+1)*(root+1) <= n) ++root;
    Int maxGap = 3*root*(root+1)+1, total = 0;
    std::vector<Int> cube{0}, sums{0};
    for (Int k = 1; k <= root; ++k) {
        Int value = k*k*k;
        // Prefix queries use only block lengths, never the full upper bound.
        if (value <= maxGap) {
            cube.push_back(value);
            sums.push_back(total);
        }
        Int length = std::min(n-value, 3*k*(k+1)+1);
        total += length + prefix(length, cube, sums);
    }
    return total;
}

int main() {
    std::cout << solve() << '\n';
}
