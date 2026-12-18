#include <iostream>
#include <algorithm>
#include <iomanip>

long long steps(long long low, long long high, long long x) {
    long long total = high - low + 1;
    while (low <= high) {
        long long y = (x + (low + x - 1) / x) / 2;
        long long last = std::min(high, (2 * y + 1 - x) * x);
        if (y != x) {
            // The entire block may reach a fixed point on its next step.
            if (y * (y - 1) < low && last <= y * (y + 1)) {
                total += last - low + 1;
            } else {
                total += steps(low, last, y);
            }
        }
        low = last + 1;
    }
    return total;
}

int main() {
    long long first = 10000000000000L;
    long long total = steps(first, 10 * first - 1, 7000000);
    std::cout << std::fixed << std::setprecision(10) << double(total) / (9 * first) << '\n';
}
