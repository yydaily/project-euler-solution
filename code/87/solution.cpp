#include <algorithm>
#include <cmath>
#include <iostream>
#include <vector>

int main() {
    constexpr int limit = 50'000'000;
    int root = static_cast<int>(std::sqrt(limit - 1));
    std::vector<bool> composite(root + 1);
    std::vector<int> squares, cubes, fourths;
    for (int p = 2; p <= root; ++p) {
        if (composite[p])
            continue;
        for (int i = p * p; i <= root; i += p)
            composite[i] = true;
        long long square = p * p;
        squares.push_back(square);
        if (square * p < limit)
            cubes.push_back(square * p);
        if (square * square < limit)
            fourths.push_back(square * square);
    }

    std::vector<bool> seen(limit);
    for (int fourth : fourths) {
        for (int cube : cubes) {
            int base = fourth + cube;
            if (base + squares.front() >= limit)
                break;
            for (int square : squares) {
                if (base + square >= limit)
                    break;
                seen[base + square] = true;
            }
        }
    }
    std::cout << std::count(seen.begin(), seen.end(), true) << '\n';
}
