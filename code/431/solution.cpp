#include <cmath>
#include <iomanip>
#include <iostream>
#include <vector>

int main() {
    double radius = 6, pi = std::acos(-1);
    double slope = std::tan(40 * pi / 180);
    int intervals = 256;
    double step = pi / (2 * intervals);
    std::vector<double> sine2(intervals + 1);
    for (int i = 0; i <= intervals; i++) {
        double s = std::sin(i * step);
        sine2[i] = s * s;
    }
    double scale = radius * radius * radius * slope;
    double total = 0;
    for (int k = (int) std::ceil(std::sqrt(2 * pi * scale / 3)); k * k <= 32 * scale / 9; k++) {
        double lo = 0, hi = radius;
        for (int j = 0; j < 50; j++) {
            double x = (lo + hi) / 2;
            double sum = 0;
            for (int i = 0; i <= intervals; i++) {
                int w = i == 0 || i == intervals ? 1 : 2 + 2 * (i % 2);
                double u = radius * radius - x * x * sine2[i];
                sum += w * std::sqrt(u) * (u + 3 * x * x * (1 - sine2[i]));
            }
            if (4 * slope * step * sum / 9 < k * k) lo = x;
            else hi = x;
        }
        total += (lo + hi) / 2;
    }
    std::cout << std::fixed << std::setprecision(9) << total << '\n';
}
