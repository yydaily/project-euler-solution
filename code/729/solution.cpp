#include <iostream>
#include <vector>
#include <iomanip>
#include <cmath>

double solve(int limit) {
    // Duval's enumeration, with 0 denoting the positive inverse.
    std::vector<int> word(limit);
    int size = 1;
    // Consecutive Lyndon words often share a long prefix.
    double x = 0;
    double total = 0, error = 0;
    while (size > 0) {
        if (size > 1) {
            double old;
            do {
                old = x;
                for (int j = size - 1; j >= 0; --j) {
                    double root = std::sqrt(x * x + 4);
                    x = (x + (word[j] == 0 ? root : -root)) * 0.5;
                }
            } while (std::abs(x - old) >= 1e-14);
            double term = 2 * size * x - error;
            double updated = total + term;
            error = (updated - total) - term;
            total = updated;
        }
        for (int i = size; i < limit; ++i) word[i] = word[i - size];
        size = limit;
        while (size > 0 && word[size - 1] == 1) --size;
        if (size > 0) word[size - 1] = 1;
    }
    return total;
}

int main() {
    std::cout << std::fixed << std::setprecision(4) << solve(25) << '\n';
}
