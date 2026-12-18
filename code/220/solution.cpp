#include <iostream>

int main() {
    long long steps = 1'000'000'000'000LL, size = 1;
    long long u = 0, v = 1;
    while (size < steps) {
        long long next = u + v;
        v -= u;
        u = next;
        size *= 2;
    }

    long long x = 0, y = 0;
    while (steps < size) {
        // Endpoint of the first half, in the current orientation.
        long long a = (u - v) / 2, b = (u + v) / 2;
        if (steps > size / 2) {
            // Walk backward from the endpoint and rotate the shorter curve left.
            x += u;
            y += v;
            steps = size - steps;
            u = -b;
            v = a;
        } else {
            u = a;
            v = b;
        }
        size /= 2;
    }
    std::cout << x + u << ',' << y + v << '\n';
}
