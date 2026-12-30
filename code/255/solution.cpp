#include <iostream>
#include <algorithm>
#include <iomanip>

long long steps(long long low, long long high, long long x) {
    long long total = high - low + 1;
    long long y = (x + (low + x - 1) / x) / 2;
    long long end = (2 * y + 1 - x) * x;
    while (low <= high) {
        long long last = std::min(high, end);
        if (y != x) {
            // Near convergence only y and y-1 can be fixed points.
            long long cut = y * (y - 1);
            if (low > (y - 1) * (y - 2)) {
                total += last - low + 1;
                if (low <= cut) total += std::min(last, cut) - low + 1;
            } else {
                total += steps(low, last, y);
            }
        }
        low = last + 1;
        ++y;
        end += 2 * x;
    }
    return total;
}

int main() {
    long long first = 10000000000000L;
    long long total = steps(first, 10 * first - 1, 7000000);
    std::cout << std::fixed << std::setprecision(10) << double(total) / (9 * first) << '\n';
}
