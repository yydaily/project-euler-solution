#include <algorithm>
#include <iomanip>
#include <iostream>
#include <tuple>
#include <vector>

struct Point { int x, y; };
struct Edge { int x, y, score; };

int cross(Point a, Point b) {
    return a.x * b.y - a.y * b.x;
}

int main() {
    long long state = 290797;
    auto coordinate = [&]() {
        state = state * state % 50515093;
        return int(state % 2000) - 1000;
    };
    std::vector<Point> points(500);
    for (auto& p : points) p = {coordinate(), coordinate()};
    std::sort(points.begin(), points.end(), [](Point a, Point b) {
        return std::tie(a.y, a.x) < std::tie(b.y, b.x);
    });

    int best = 0;
    for (int start = 0; start < 500; ++start) {
        std::vector<Point> rays;
        auto [ox, oy] = points[start];
        for (int i = start + 1; i < 500; ++i)
            rays.push_back({points[i].x - ox, points[i].y - oy});
        std::sort(rays.begin(), rays.end(), [](Point a, Point b) {
            if (cross(a, b) != 0) return cross(a, b) > 0;
            return std::tie(a.y, a.x) > std::tie(b.y, b.x);
        });
        int n = int(rays.size());
        std::vector<std::vector<Edge>> incoming(n);
        for (int i = 0; i < n; ++i) {
            auto [x, y] = rays[i];
            bool nearest = i + 1 == n || cross(rays[i], rays[i + 1]) != 0;
            int bx = 0, by = 0;
            for (int j = i + 1; j < n; ++j) {
                int area = cross(rays[i], rays[j]);
                int dx = rays[j].x - x, dy = rays[j].y - y;
                // A previous direction strictly to the left blocks this triangle.
                if (area == 0 || bx * dy < by * dx) continue;
                bx = dx;
                by = dy;
                int prefix = 0;
                if (nearest) {
                    for (auto [a, b, score] : incoming[i])
                        if (a * dy > b * dx) prefix = std::max(prefix, score);
                }
                incoming[j].push_back({dx, dy, prefix + area});
                best = std::max(best, prefix + area);
            }
        }
    }
    std::cout << std::fixed << std::setprecision(1) << best / 2.0 << '\n';
}
