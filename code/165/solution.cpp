#include <algorithm>
#include <array>
#include <iostream>
#include <numeric>
#include <vector>

struct Segment {
    int x, y, a, b;  // Start point and displacement.
};

bool interior(int t, int det) {
    return (0 < t && t < det) || (det < t && t < 0);
}

int main() {
    long long seed = 290797;
    auto next = [&]() {
        seed = seed * seed % 50515093;
        return int(seed % 500);
    };
    std::vector<Segment> lines;
    std::vector<std::array<int, 3>> points;
    for (int i = 0; i < 5000; ++i) {
        int x = next(), y = next(), a = next() - x, b = next() - y;
        for (auto [u, v, c, d] : lines) {
            int det = a * d - b * c;
            int dx = u - x, dy = v - y;
            int t = dx * d - dy * c;
            int s = dx * b - dy * a;
            if (!interior(t, det) || !interior(s, det)) continue;

            // Normalize homogeneous coordinates to a positive denominator.
            int px = x * det + a * t, py = y * det + b * t;
            int g = std::gcd(std::gcd(px, py), det);
            if (det < 0) g = -g;
            points.push_back({px / g, py / g, det / g});
        }
        lines.push_back({x, y, a, b});
    }
    std::sort(points.begin(), points.end());
    std::cout << std::unique(points.begin(), points.end()) - points.begin() << '\n';
}
