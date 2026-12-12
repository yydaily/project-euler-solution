#include <algorithm>
#include <fstream>
#include <iostream>
using namespace std;

constexpr int side = 20;

int largestProduct(const int (&grid)[side][side]) {
    const int directions[][2] = {{0, 1}, {1, 0}, {1, 1}, {1, -1}};
    int best = 0;
    for (const auto &direction : directions) {
        const int dr = direction[0], dc = direction[1];
        // The fourth cell is three steps from the start.
        const int firstCol = max(0, -3 * dc);
        const int endCol   = side - max(0, 3 * dc);
        for (int row = 0; row < side - 3 * dr; ++row) {
            for (int col = firstCol; col < endCol; ++col) {
                int product = grid[row][col];
                for (int step = 1; step < 4; ++step)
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
