#include <iostream>
#include <vector>
#include <iomanip>
#include <algorithm>

double solve(int faces) {
    int states = 1 << (2*faces);
    std::vector<double> value(states);
    while (true) {
        double error = 0;
        for (int mask = 1; mask < states; ++mask) {
            double total = 0;
            for (int x = 1; x <= faces; ++x) {
                double vx = value[mask ^ (1 << (x-1))];
                total += std::min(vx, value[mask ^ (1 << (2*x-1))]);
                // Swapping the dice leaves all choices unchanged.
                for (int y = 1; y < x; ++y) {
                    double v = std::min(vx, value[mask ^ (1 << (y-1))]);
                    total += 2*std::min(v, value[mask ^ (1 << (x+y-1))]);
                }
            }
            double v = 1+total/(faces*faces);
            error = std::max(error, v-value[mask]);
            value[mask] = v;
        }
        if (error < 1e-11) return value[states-1];
    }
}

int main() {
    std::cout << std::fixed << std::setprecision(6) << solve(6) << '\n';
}
