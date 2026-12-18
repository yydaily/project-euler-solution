#include <algorithm>
#include <iostream>
#include <vector>

int main() {
    long long remaining = 1'000'000'000 - 1, total = 0;
    // Number of nodes of cost d in the infinite binary tree.
    std::vector<long long> ways{1};
    for (int d = 0; remaining > 0; ++d) {
        if (d > 0) ways.push_back(ways[d - 1] + (d >= 4 ? ways[d - 4] : 0));
        long long take = std::min(remaining, ways[d]);
        total += take * (d + 5);
        remaining -= take;
    }
    std::cout << total << '\n';
}
