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
        for (int first = 0, end; first < n; first = end) {
            end = first + 1;
            while (end < n && cross(rays[first], rays[end]) == 0) ++end;
            // Process sources nearest first so incoming edges are in angular order.
            for (int i = end - 1; i >= first; --i) {
                auto [x, y] = rays[i];
                const auto& previous = incoming[i];
                std::size_t cursor = i == end - 1 ? 0 : previous.size();
                int bx = 0, by = 0, prefix = 0;
                for (int j = end; j < n; ++j) {
                    int dx = rays[j].x - x, dy = rays[j].y - y;
                    if (bx * dy < by * dx) continue;
                    bx = dx;
                    by = dy;
                    // Valid outgoing directions only turn left.
                    while (cursor < previous.size()) {
                        auto [a, b, score] = previous[cursor];
                        if (a * dy <= b * dx) break;
                        prefix = std::max(prefix, score);
                        ++cursor;
                    }
                    int score = prefix + cross(rays[i], rays[j]);
                    incoming[j].push_back({dx, dy, score});
                    best = std::max(best, score);
                }
            }
        }
    }
    std::cout << std::fixed << std::setprecision(1) << best / 2.0 << '\n';
}
