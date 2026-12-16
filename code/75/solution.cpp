#include <algorithm>
#include <iostream>
#include <numeric>
#include <vector>

int main() {
    constexpr int limit = 1500000;
    std::vector<unsigned char> count(limit + 1);
    for (int m = 2; 2 * m * (m + 1) <= limit; ++m) {
        // Opposite parity and coprimality generate each primitive triple once.
        for (int n = 1 + m % 2; n < m; n += 2) {
            int perimeter = 2 * m * (m + n);
            if (perimeter > limit)
                break;
            if (std::gcd(m, n) != 1)
                continue;
            for (int length = perimeter; length <= limit; length += perimeter)
                if (count[length] < 2)
                    ++count[length];
        }
    }
    std::cout << std::count(count.begin(), count.end(), 1) << '\n';
}
