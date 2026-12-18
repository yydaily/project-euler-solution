#include <iostream>
#include <algorithm>
#include <cmath>

int xs[16];
int ys[16];
int size = 0;

long long visit(int start, long long a, long long b) {
    long long total = std::min(std::abs(a), std::abs(b));
    for (int i = start; i < size; ++i) {
        long long x = xs[i], y = ys[i];
        total += visit(i + 1, a*x - b*y, a*y + b*x);
        total += visit(i + 1, a*x + b*y, b*x - a*y);
    }
    return total;
}

int main() {
    for (int p = 5; p < 150; p += 4) {
        bool prime = true;
        for (int d = 2; d * d <= p; ++d)
            if (p % d == 0) prime = false;
        if (!prime) continue;
        for (int x = 1; x * x < p; ++x) {
            int y = (int) std::sqrt(p - x * x);
            if (x * x + y * y == p) {
                xs[size] = x;
                ys[size++] = y;
                break;
            }
        }
    }

    // Fix the first factor to remove conjugate duplicates.
    long long total = 0;
    for (int i = 0; i < size; ++i) total += visit(i + 1, xs[i], ys[i]);
    std::cout << total << '\n';
}
