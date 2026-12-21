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
    std::vector<Int> cube{0, 1}, sums{0, 0};
    for (Int i = 2; i*i*i <= n; ++i) {
        Int length = i*i*i - cube.back();
        Int block = length + prefix(length, cube, sums);
        sums.push_back(sums.back() + block);
        cube.push_back(i*i*i);
    }
    return prefix(n, cube, sums);
}

int main() {
    std::cout << solve() << '\n';
}
