#include <iostream>

int main() {
    constexpr long long limit = 1'000'000'000;
    // x^2 - 3y^2 = 4. The first nondegenerate solution gives sides 5, 5, 6.
    long long x = 14, y = 8, total = 0;
    while (true) {
        int delta = x % 3 == 2 ? 1 : -1;
        long long perimeter = x + 2 * delta;
        if (perimeter > limit)
            break;
        total += perimeter;
        long long next_x = 2 * x + 3 * y;
        y = x + 2 * y;
        x = next_x;
    }
    std::cout << total << '\n';
}
