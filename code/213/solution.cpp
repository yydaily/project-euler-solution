#include <array>
#include <iomanip>
#include <iostream>
#include <vector>

int main() {
    constexpr int side = 30, cells = side * side;
    std::array<std::vector<int>, cells> neighbors;
    std::array<std::vector<int>, 2> groups;
    for (int i = 0; i < cells; ++i) {
        groups[(i / side + i % side) % 2].push_back(i);
        if (i >= side) neighbors[i].push_back(i - side);
        if (i + side < cells) neighbors[i].push_back(i + side);
        if (i % side > 0) neighbors[i].push_back(i - 1);
        if (i % side < side - 1) neighbors[i].push_back(i + 1);
    }

    double expected = 0;
    // Reflect into one quadrant, then across its diagonal.
    for (int r = 0; r < side / 2; ++r) {
        for (int c = 0; c <= r; ++c) {
            // prob[i] is the chance to reach this target starting from i.
            std::array<double, cells> prob{};
            int color = (r + c) % 2;
            prob[r * side + c] = 1;
            for (int step = 0; step < 50; ++step) {
                // Each update reads only the opposite color.
                color ^= 1;
                for (int i : groups[color]) {
                    double sum = 0;
                    for (int j : neighbors[i]) sum += prob[j];
                    prob[i] = sum / neighbors[i].size();
                }
            }
            double empty = 1;
            for (int i : groups[color]) empty *= 1 - prob[i];
            expected += (r == c ? 4 : 8) * empty;
        }
    }
    std::cout << std::fixed << std::setprecision(6) << expected << '\n';
}
