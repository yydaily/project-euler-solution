#include <algorithm>
#include <cmath>
#include <iostream>
#include <utility>
#include <vector>

double side(double x, double y) {
    return 2 * (1 - x * y) / (std::sqrt((x - y) * (x - y) + 4) + x + y);
}

double smallest(double x, double y, int left, int below) {
    double s = side(x, y), result = s;
    if (left) result = std::min(result, smallest(x + s, y, left - 1, below));
    if (below) result = std::min(result, smallest(x, y + s, left, below - 1));
    return result;
}

int rank_of_last(int left, int below) {
    double cutoff = smallest(1, 0, left, below);
    int count = 0;
    std::vector<std::pair<double, double>> stack{{1, 0}};
    while (!stack.empty()) {
        auto [x, y] = stack.back();
        stack.pop_back();
        double s = side(x, y);
        if (s < cutoff) continue;
        ++count;
        // Visit the upper branch first so the long bottom row stays off the stack.
        stack.emplace_back(x + s, y);
        stack.emplace_back(x, y + s);
    }
    return count;
}

int main() {
    std::cout << rank_of_last(3, 3) << '\n';
}
