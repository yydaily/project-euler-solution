#include <algorithm>
#include <iostream>
#include <numeric>
#include <vector>

int main() {
    // Every perimeter is even, so index by half the perimeter.
    constexpr int halfLimit = 1500000 / 2;
    std::vector<unsigned char> count(halfLimit + 1);
    for (int m = 2; m * (m + 1) <= halfLimit; ++m) {
        // Opposite parity and coprimality generate each primitive triple once.
        for (int n = 1 + m % 2; n < m; n += 2) {
            int half = m * (m + n);
            if (half > halfLimit)
                break;
            if (std::gcd(m, n) != 1)
                continue;
            for (int h = half; h <= halfLimit; h += half)
                if (count[h] < 2)
                    ++count[h];
        }
    }
    std::cout << std::count(count.begin(), count.end(), 1) << '\n';
}
