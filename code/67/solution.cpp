#include <algorithm>
#include <fstream>
#include <iostream>
#include <vector>

int main() {
    std::ifstream input("in");
    if (!input)
        input.open("code/67/in");

    int rows;
    if (!(input >> rows) || rows <= 0)
        return 1;
    std::vector<int> best(rows);
    for (int row = 0; row < rows; ++row) {
        int left = 0;
        for (int col = 0; col <= row; ++col) {
            int value;
            if (!(input >> value))
                return 1;
            // Save the previous row's entry before overwriting it.
            int above = best[col];
            int parent = col == 0 ? above : (col == row ? left : std::max(left, above));
            best[col] = parent + value;
            left = above;
        }
    }
    std::cout << *std::max_element(best.begin(), best.end()) << '\n';
}
