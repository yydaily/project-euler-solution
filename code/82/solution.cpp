#include <algorithm>
#include <fstream>
#include <iostream>
#include <vector>

int main() {
    std::ifstream input("in");
    if (!input)
        input.open("code/82/in");
    int n;
    if (!(input >> n) || n <= 0)
        return 1;
    std::vector<std::vector<int>> grid(n, std::vector<int>(n));
    for (auto& row : grid)
        for (int& cost : row)
            if (!(input >> cost))
                return 1;

    std::vector<int> best(n);
    for (int r = 0; r < n; ++r)
        best[r] = grid[r][0];
    for (int c = 1; c < n; ++c) {
        // Enter from the left or move down, then allow upward paths.
        best[0] += grid[0][c];
        for (int r = 1; r < n; ++r)
            best[r] = grid[r][c] + std::min(best[r], best[r - 1]);
        for (int r = n - 2; r >= 0; --r)
            best[r] = std::min(best[r], best[r + 1] + grid[r][c]);
    }
    std::cout << *std::min_element(best.begin(), best.end()) << '\n';
}
