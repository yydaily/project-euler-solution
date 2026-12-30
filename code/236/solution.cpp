#include <iostream>
#include <numeric>

bool feasible(int u, int v) {
    // The B/A spoiled counts are in ratios 5u/(59v), 41u/(90v) and u/v.
    int g = std::gcd(5 * u, 59 * v);
    int a = 59 * v / g, b = 5 * u / g;
    if (b > 640) return false;
    g = std::gcd(41 * u, 90 * v);
    int c = 90 * v / g, d = 41 * u / g;
    if (d > 3776) return false;

    // Combine the three products with ratio u/v into one multiplier z.
    int max_z = 1888 / u + 3776 / u + 5664 / u;
    int first = 6 * v * a - 5 * u * b;
    int fourth = 6 * v * c - 5 * u * d;
    int unit = 5 * u * u - 6 * v * v;
    for (int x = 1; x <= 640 / b; ++x) {
        for (int y = 1; y <= 3776 / d; ++y) {
            int sum = first * x + fourth * y;
            if (sum % unit == 0 && sum / unit >= 3 && sum / unit <= max_z) return true;
        }
    }
    return false;
}

int main() {
    int best_u = 59, best_v = 41;  // m = 1
    for (int u = 1; u <= 1888; ++u) {
        // Only factors of 5 and 41 can still cancel against v.
        int b0 = 5 * u / std::gcd(u, 59), d0 = 41 * u / std::gcd(u, 90);
        if (b0 > 5 * 640) continue;
        int step = (b0 > 640 ? 5 : 1) * (d0 > 3776 ? 41 : 1);
        for (int v = step; u * best_v > best_u * v; v += step) {
            if (std::gcd(u, v) == 1 && feasible(u, v)) {
                best_u = u;
                best_v = v;
                break;
            }
        }
    }
    int g = std::gcd(41 * best_u, 59 * best_v);
    std::cout << 41 * best_u / g << '/' << 59 * best_v / g << '\n';
}
