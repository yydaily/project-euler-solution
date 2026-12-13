#include <algorithm>
#include <fstream>
#include <iostream>
#include <vector>
using namespace std;

int main() {
    ifstream input("in");
    if (!input)
        input.open("code/18/in");

    int rows;
    if (!(input >> rows) || rows <= 0)
        return 1;

    vector<vector<int>> triangle(rows);
    for (int row = 0; row < rows; ++row) {
        triangle[row].resize(row + 1);
        for (int &value : triangle[row])
            if (!(input >> value))
                return 1;
    }

    // Each entry becomes the best path sum from that position to the bottom.
    for (int row = rows - 2; row >= 0; --row) {
        const auto &below = triangle[row + 1];
        for (int col = 0; col <= row; ++col)
            triangle[row][col] += max(below[col], below[col + 1]);
    }
    cout << triangle[0][0] << '\n';
    return 0;
}
