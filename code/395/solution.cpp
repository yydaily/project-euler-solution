#include <algorithm>
#include <cmath>
#include <cstdio>
#include <vector>

struct Node {
    double x, a, b;
};

double support(double a, double b) {
    std::vector<Node> level{{0, a, b}};
    double best = 0;
    while (!level.empty()) {
        std::vector<Node> children;
        for (auto [x, u, v] : level) {
            // Even the most distant descendant lies within ten side lengths.
            if (x + 10 * std::hypot(u, v) <= best + 1e-14) continue;
            double top = x - v;
            best = std::max(best, std::max(x, top) + std::max(0.0, u));
            double p = 0.64 * u - 0.48 * v, q = 0.48 * u + 0.64 * v;
            children.push_back({top, p, q});
            children.push_back({top + p, u - p, v - q});
        }
        level.swap(children);
    }
    return best;
}

int main() {
    double width = support(1, 0) + support(-1, 0);
    double height = support(0, 1) + support(0, -1);
    std::printf("%.10f\n", width * height);
}
