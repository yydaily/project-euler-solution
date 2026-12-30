#include <iostream>
#include <algorithm>
#include <cmath>
#include <iomanip>

int gcd(int a, int b) {
    return b == 0 ? a : gcd(b, a % b);
}

bool before(int x, int y, int u, int v) {
    return y < v || (y == v && x < u);
}

int main() {
    constexpr int limit = 100000, bound = limit / 5 + 10;
    double total = 0;
    // B+C = g*(p,q), B-C = t*(-q,p). A is the lowest vertex.
    for (int g = 1; g <= bound; ++g) {
        // q >= 1 implies 2*abs(p) <= p*p + q*q. Parity forces t == g mod 2.
        int first = (int) std::sqrt(std::max(0, 3 * g * g - 20 * g - 1)) + 1;
        first += (first + g) % 2;
        int last = (int) std::sqrt(3 * g * g + 20 * g + 100);
        for (int t = first; t <= last; t += 2) {
            int d = 3 * g * g - t * t;
            int radius = std::min(bound / g, (40 * g + 100) / std::abs(d));
            // The sign of d is the sign of 2*g*p - 5.
            int low = d > 0 ? 2 / g + 1 : -radius;
            int high = d > 0 ? radius : std::min(radius, 2 / g);
            for (int p = low; p <= high; ++p) {
                int num = 40 * g * p - 100;
                if (num % d != 0) continue;
                int q2 = num / d - p * p;
                if (q2 <= 0) continue;
                int q = (int) std::sqrt(q2);
                if (q * q != q2 || gcd(std::abs(p), q) != 1) continue;
                int u = g * p, v = g * q;
                if ((u - t * q) % 2 != 0 || (v + t * p) % 2 != 0) continue;
                int ax = 5 - u, ay = -v;
                int bx = (u - t * q) / 2, by = (v + t * p) / 2;
                int cx = (u + t * q) / 2, cy = (v - t * p) / 2;
                if (!before(ax, ay, bx, by) || !before(ax, ay, cx, cy)) continue;
                double length = std::hypot(ax - bx, ay - by) + std::hypot(bx - cx, by - cy)
                              + std::hypot(cx - ax, cy - ay);
                if (length <= limit) total += length;
            }
        }
    }
    std::cout << std::fixed << std::setprecision(4) << total << '\n';
}
