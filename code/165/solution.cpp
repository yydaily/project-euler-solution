#include <algorithm>
#include <array>
#include <iostream>
#include <map>
#include <numeric>
#include <utility>
#include <vector>

struct Segment {
    int x, y, a, b;  // Start point and displacement.
};

bool interior(int t, int det) {
    return (0 < t && t < det) || (det < t && t < 0);
}

std::vector<Segment> segments() {
    long long seed = 290797;
    auto next = [&]() {
        seed = seed * seed % 50515093;
        return int(seed % 500);
    };
    // Ordering points by 500*x+y gives their order along each line.
    std::map<std::array<int, 3>, std::vector<std::pair<int, int>>> groups;
    for (int i = 0; i < 5000; ++i) {
        int x = next(), y = next(), a = next() - x, b = next() - y;
        int lo = 500 * x + y, hi = 500 * (x + a) + y + b;
        if (lo == hi) continue;
        int g = std::gcd(a, b);
        if (lo > hi) {
            std::swap(lo, hi);
            g = -g;
        }
        int u = a / g, v = b / g;
        groups[{u, v, u * y - v * x}].emplace_back(lo, hi);
    }

    std::vector<Segment> lines;
    auto append = [&](int lo, int hi) {
        lines.push_back({lo / 500, lo % 500, hi / 500 - lo / 500, hi % 500 - lo % 500});
    };
    for (auto& [key, intervals] : groups) {
        std::sort(intervals.begin(), intervals.end());
        auto [lo, hi] = intervals.front();
        for (size_t i = 1; i < intervals.size(); ++i) {
            auto [left, right] = intervals[i];
            if (left < hi) {  // Touching endpoints must stay excluded.
                hi = std::max(hi, right);
            } else {
                append(lo, hi);
                lo = left;
                hi = right;
            }
        }
        append(lo, hi);
    }
    return lines;
}

int main() {
    const auto lines = segments();
    std::vector<long long> hits;
    int total = 0;
    for (size_t i = 0; i < lines.size(); ++i) {
        auto [x, y, a, b] = lines[i];
        hits.clear();
        for (size_t j = 0; j < i; ++j) {
            auto [u, v, c, d] = lines[j];
            int det = a * d - b * c;
            int dx = u - x, dy = v - y;
            int t = dx * d - dy * c;
            int s = dx * b - dy * a;
            if (!interior(t, det) || !interior(s, det)) continue;

            // Denominators below 2^19 separate unequal parameters by more than 2^-38.
            hits.push_back(t * (1LL << 38) / det);
        }
        // A repeated parameter means two earlier segments already intersected there.
        std::sort(hits.begin(), hits.end());
        for (size_t j = 0; j < hits.size(); ++j) {
            if (j > 0 && hits[j - 1] == hits[j]) continue;
            if (j + 1 < hits.size() && hits[j] == hits[j + 1]) continue;
            ++total;
        }
    }
    std::cout << total << '\n';
}
