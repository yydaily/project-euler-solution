#include <cmath>
#include <cstdio>

double quadrant(double x, int count, bool area) {
    double prev = 0, height = 1, sum = 0;
    for (int i = 0; i < count; ++i) {
        if (x >= 1) return x;
        sum += (x - prev) * height;
        double y = std::sqrt((1 - x) * (1 + x));
        // Rationalize height - y near the top of the circle.
        double step = y * (x - prev) * (x + prev) / (x * (height + y));
        prev = x;
        x += step;
        height = y;
    }
    return area ? sum + (1 - prev) * height : x;
}

double solve(int n) {
    double lo = 0, hi = 1;
    for (int i = 0; i < 60; ++i) {
        double mid = (lo + hi) / 2;
        if (quadrant(mid, n / 2, false) < 1) lo = mid;
        else hi = mid;
    }
    return 4 * quadrant(lo, n / 2, true);
}

int main() {
    std::printf("%.10f\n", solve(400));
}
