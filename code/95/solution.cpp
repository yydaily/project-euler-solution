#include <algorithm>
#include <iostream>
#include <vector>

int main() {
    constexpr int limit = 1'000'000;
    std::vector<int> successor(limit + 1);
    for (int d = 1; d <= limit / 2; ++d)
        for (int m = 2 * d; m <= limit; m += d)
            successor[m] += d;

    // 0 = unseen, -1 = finished, positive = 1-based position on this path.
    std::vector<int> position(limit + 1), path;
    int best_length = 0, best_member = 0;
    for (int start = 1; start <= limit; ++start) {
        if (position[start] != 0)
            continue;
        path.clear();
        int value = start;
        while (value > 0 && value <= limit && position[value] == 0) {
            path.push_back(value);
            position[value] = static_cast<int>(path.size());
            value = successor[value];
        }

        if (value > 0 && value <= limit && position[value] > 0) {
            int first = position[value] - 1;
            int length = static_cast<int>(path.size()) - first;
            int member = *std::min_element(path.begin() + first, path.end());
            if (length > best_length || (length == best_length && member < best_member)) {
                best_length = length;
                best_member = member;
            }
        }
        for (int node : path)
            position[node] = -1;
    }
    std::cout << best_member << '\n';
}
