#include <iostream>
#include <vector>
#include <iomanip>
#include <algorithm>

double solve(int faces) {
    int states = 1 << (2*faces);
    std::vector<double> a(states), b(states);
    while (true) {
        double error = 0;
        for (int mask = 1; mask < states; ++mask) {
            double total = 0;
            for (int x = 1; x <= faces; ++x) {
                for (int y = 1; y <= faces; ++y) {
                    double v = a[mask ^ (1 << (x-1))];
                    v = std::min(v, a[mask ^ (1 << (y-1))]);
                    total += std::min(v, a[mask ^ (1 << (x+y-1))]);
                }
            }
            b[mask] = 1+total/(faces*faces);
            error = std::max(error, b[mask]-a[mask]);
        }
        if (error < 1e-11) return b[states-1];
        a.swap(b);
    }
}

int main() {
    std::cout << std::fixed << std::setprecision(6) << solve(6) << '\n';
}
