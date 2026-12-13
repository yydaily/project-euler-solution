#include <algorithm>
#include <fstream>
#include <iostream>
using namespace std;

constexpr int side = 20;

int largestProduct(const int grid[][side]) {
    const int directions[][2] = {{0, 1}, {1, 0}, {1, 1}, {1, -1}};
    int best = 0;
    for (const auto &direction : directions) {
        const int dr = direction[0], dc = direction[1];
        for (int row = 0; row < side; ++row) {
            for (int col = 0; col < side; ++col) {
                const int endRow = row + 3 * dr;
                const int endCol = col + 3 * dc;
                if (endRow < 0 || endRow >= side || endCol < 0 || endCol >= side)
                    continue;

                int product = 1;
                for (int step = 0; step < 4; ++step)
                    product *= grid[row + step * dr][col + step * dc];
                best = max(best, product);
            }
        }
    }
    return best;
}

int main() {
    ifstream input("in");
    if (!input)
        input.open("code/11/in");

    int grid[side][side];
    for (auto &row : grid)
        for (int &value : row)
            if (!(input >> value))
                return 1;

    cout << largestProduct(grid) << '\n';
    return 0;
}
