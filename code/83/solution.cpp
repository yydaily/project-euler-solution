#include <functional>
#include <limits>
#include <queue>
#include <tuple>
#include <fstream>
#include <iostream>
#include <vector>

int main() {
    std::ifstream input("in");
    if (!input)
        input.open("code/83/in");
    int n;
    if (!(input >> n) || n <= 0)
        return 1;
    std::vector<std::vector<int>> grid(n, std::vector<int>(n));
    for (auto& row : grid)
        for (int& cost : row)
            if (!(input >> cost))
                return 1;

    using State = std::tuple<int, int, int>; // cost, row, column
    std::priority_queue<State, std::vector<State>, std::greater<State>> queue;
    std::vector<std::vector<int>> best(n, std::vector<int>(n, std::numeric_limits<int>::max()));
    best[0][0] = grid[0][0];
    queue.emplace(best[0][0], 0, 0);
    constexpr int step[] = {-1, 0, 1, 0, -1};
    while (!queue.empty()) {
        auto [cost, r, c] = queue.top();
        queue.pop();
        if (cost != best[r][c])
            continue;
        if (r == n - 1 && c == n - 1) {
            std::cout << cost << '\n';
            return 0;
        }
        for (int i = 0; i < 4; ++i) {
            int x = r + step[i], y = c + step[i + 1];
            if (x < 0 || x >= n || y < 0 || y >= n)
                continue;
            int candidate = cost + grid[x][y];
            if (candidate < best[x][y]) {
                best[x][y] = candidate;
                queue.emplace(candidate, x, y);
            }
        }
    }
}
