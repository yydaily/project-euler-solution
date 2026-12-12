#include <iostream>
using namespace std;

int main() {
    const long long perimeter = 1000;
    for (long long a = 1; 3 * a < perimeter; ++a) {
        // Substitute c = perimeter - a - b into a^2 + b^2 = c^2 and solve for b.
        const long long numerator   = perimeter * (perimeter - 2 * a);
        const long long denominator = 2 * (perimeter - a);
        if (numerator % denominator != 0)
            continue;

        const long long b = numerator / denominator;
        const long long c = perimeter - a - b;
        if (a < b && b < c) {
            cout << a * b * c << '\n';
            return 0;
        }
    }
    return 0;
}
