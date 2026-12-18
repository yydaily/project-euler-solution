#include <algorithm>
#include <iostream>
#include <unordered_map>
#include <utility>
#include <vector>

constexpr int width = 32;
std::unordered_map<int, int> ids;
std::vector<std::pair<int, int>> pairs;

int rowId(int mask) {
    return ids.emplace(mask, ids.size()).first->second;
}

void extend(int x, int y, int a, int b) {
    if (x == y) {
        if (x == width) pairs.emplace_back(rowId(a), rowId(b));
        return;
    }
    // Only the other endpoint can cause a new crack.
    for (int length : {2, 3}) {
        int end = std::min(x, y) + length;
        if (end > width) continue;
        int seam = end == width ? 0 : 1 << end;
        if (x < y) extend(end, y, a | seam, b);
        else extend(x, end, a, b | seam);
    }
}

int main() {
    // The first bricks must differ. Generate each unordered pair once.
    extend(2, 3, 1 << 2, 1 << 3);
    std::vector<long long> ways(ids.size(), 1);
    for (int height = 2; height <= 5; ++height) {
        std::vector<long long> next(ids.size());
        for (auto [a, b] : pairs) {
            next[a] += ways[b];
            next[b] += ways[a];
        }
        ways.swap(next);
    }

    // Join two five-row walls across their middle seam in either order.
    long long total = 0;
    for (auto [a, b] : pairs) total += 2 * ways[a] * ways[b];
    std::cout << total << '\n';
}
