#include <algorithm>
#include <iostream>
#include <vector>

int main() {
    constexpr int limit = 1000000;
    std::vector<int> count(limit);
    // u = 4d - y, so n = u(4d - u) and z = 3d - u > 0.
    for (int u = 1; u * u < 3 * limit; ++u) {
        int minD = u / 3 + 1;
        int first = u * (4 * minD - u);
        for (int n = first; n < limit; n += 4 * u)
            ++count[n];
    }
    std::cout << std::count(count.begin(), count.end(), 10) << '\n';
}
