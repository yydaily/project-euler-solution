#include <algorithm>
#include <iostream>
#include <vector>

int best(int n) {
    // Each diagonal adds one more leading bit to the block maps.
    std::vector<std::vector<int>> maps;
    std::vector<int> scratch(n + 1);
    for (int d = 0; d <= n + 1; ++d) {
        std::vector<int> block(n + 1);
        for (int t = 0; t + d <= n; ++t) block[t] = t + d;
        for (auto& left : maps) {
            for (int i = 0; i <= n; ++i) scratch[i] = left[block[i]];
            left.swap(block);
            block.swap(scratch);  // Reuse the old left table as scratch.
        }
        if (std::count(block.begin(), block.end(), block[0]) == n + 1)
            return block[0];
        maps.push_back(std::move(block));
    }
    return 0;
}

int main() {
    long long sum = 0;
    for (int n = 1; n <= 1000; ++n) {
        long long m = best(n);
        sum += m * m * m;
    }
    std::cout << sum << '\n';
}
