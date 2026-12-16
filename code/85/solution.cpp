#include <algorithm>
#include <cstdlib>
#include <iostream>

long long triangular(long long n) {
    return n * (n + 1) / 2;
}

int main() {
    constexpr long long target = 2'000'000;
    long long area = 0, best = target;
    for (int width = 1;; ++width) {
        long long factor = triangular(width);
        if (factor * factor >= target + best)
            break;
        // Find the first height whose rectangle count reaches the target.
        int low = width, high = width;
        while (factor * triangular(high) < target)
            high *= 2;
        while (low < high) {
            int mid = (low + high) / 2;
            if (factor * triangular(mid) < target)
                low = mid + 1;
            else
                high = mid;
        }
        for (int height = std::max(width, low - 1); height <= low; ++height) {
            long long error = std::abs(factor * triangular(height) - target);
            if (error < best) {
                best = error;
                area = width * height;
            }
        }
    }
    std::cout << area << '\n';
}
