#include <algorithm>
#include <iostream>
#include <vector>

struct Box {
    int x, y, z, x1, y1, z1;
};

long long volume(const std::vector<Box>& boxes) {
    long long total = 0;
    std::vector<Box> overlaps;
    for (std::size_t i = 0; i < boxes.size(); ++i) {
        const auto& a = boxes[i];
        overlaps.clear();
        // Count only the part not covered by any later box.
        for (std::size_t j = i + 1; j < boxes.size(); ++j) {
            const auto& b = boxes[j];
            if (b.x >= a.x1) break;
            if (b.y >= a.y1 || b.y1 <= a.y || b.z >= a.z1 || b.z1 <= a.z) continue;
            // b.x >= a.x, so the intersections remain sorted by their left edge.
            overlaps.push_back({b.x, std::max(a.y, b.y), std::max(a.z, b.z),
                                std::min(a.x1, b.x1), std::min(a.y1, b.y1), std::min(a.z1, b.z1)});
        }
        total += 1LL * (a.x1 - a.x) * (a.y1 - a.y) * (a.z1 - a.z) - volume(overlaps);
    }
    return total;
}

int main() {
    constexpr int count = 50'000;
    std::vector<int> s(6 * count + 1);
    for (int k = 1; k <= 6 * count; ++k) {
        if (k <= 55)
            s[k] = (100003 - 200003 * k + 300007LL * k * k * k) % 1'000'000;
        else
            s[k] = (s[k - 24] + s[k - 55]) % 1'000'000;
    }
    // Clip each box to disjoint 800-by-800 cells in the yz-plane.
    constexpr int width = 800;
    constexpr int side = (10000 + 399 + width - 1) / width;
    std::vector<std::vector<Box>> cells(side * side);
    for (int i = 1; i <= 6 * count; i += 6) {
        int x = s[i] % 10000, y = s[i + 1] % 10000, z = s[i + 2] % 10000;
        int x1 = x + 1 + s[i + 3] % 399;
        int y1 = y + 1 + s[i + 4] % 399;
        int z1 = z + 1 + s[i + 5] % 399;
        for (int j = y / width * width; j < y1; j += width) {
            for (int k = z / width * width; k < z1; k += width) {
                cells[j / width * side + k / width].push_back({
                    x, std::max(y, j), std::max(z, k),
                    x1, std::min(y1, j + width), std::min(z1, k + width)});
            }
        }
    }
    long long total = 0;
    for (auto& cell : cells) {
        std::sort(cell.begin(), cell.end(), [](const Box& a, const Box& b) { return a.x < b.x; });
        total += volume(cell);
    }
    std::cout << total << '\n';
}
