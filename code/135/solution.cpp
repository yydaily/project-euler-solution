#include <algorithm>
#include <iostream>
#include <vector>

int main() {
    constexpr int limit = 1000000;
    // n is 0 or 3 modulo 4, so n / 2 uniquely identifies it.
    std::vector<unsigned char> count(limit / 2);
    // u = 4d - y, so n = u(4d - u) and z = 3d - u > 0.
    for (int u = 1; u * u < 3 * limit; ++u) {
        int minD = u / 3 + 1;
        int first = u * (4 * minD - u);
        for (int i = first / 2; i < limit / 2; i += 2 * u)
            if (count[i] < 11)
                ++count[i];
    }
    std::cout << std::count(count.begin(), count.end(), 10) << '\n';
}
