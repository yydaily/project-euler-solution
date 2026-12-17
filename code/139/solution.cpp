#include <iostream>

int main() {
    constexpr int limit = 100000000;
    // Primitive perimeters from (a+b)^2 - 2c^2 = -1.
    int previous = 2, perimeter = 12, total = 0;
    while (perimeter < limit) {
        total += (limit - 1) / perimeter;
        int next = 6 * perimeter - previous;
        previous = perimeter;
        perimeter = next;
    }
    std::cout << total << '\n';
}
