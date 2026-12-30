#include <iostream>
#include <vector>
#include <cmath>

int solve(int loops) {
    const double pi = std::acos(-1.0), target = 2 * pi * loops;
    const int scale = 1 << 20;
    double h = 0, angle = 0, hError = 0, angleError = 0;
    bool finish = false;
    int i = 1;
    while (true) {
        // Approximate each odd-sized block by its central angle.
        int size = finish ? 1 : 2*(i/scale)+1;
        int m = i + size/2;
        if (i < scale) {
            double term = 1.0/i - hError;
            double updated = h + term;
            hError = (updated-h) - term;
            h = updated;
        } else {
            h = std::log(m) + 0.5772156649015329 + 0.5/m;
        }

        double z = (1-h/(4.0*m))/((m+1)*h+1);
        double increment = size*std::asin(std::sqrt(z));
        if (size > 1 && angle + increment + pi/2 >= target - 1e-6) {
            finish = true;
            continue;
        }
        if (size == 1 && angle + pi/2 > target && angle + std::acos(std::sqrt(h/i)/2) > target)
            return i + 1;
        double term = increment - angleError;
        double updated = angle + term;
        angleError = (updated-angle) - term;
        angle = updated;
        i += size;
    }
}

int main() {
    std::cout << solve(2020) << '\n';
}
