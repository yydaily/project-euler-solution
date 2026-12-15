#include <iostream>
#include <numeric>
using namespace std;

int main() {
    int numerator = 1, denominator = 1;

    // Cancelling c in (10a + c) / (10c + b) leaves a/b, with a < b < c.
    for (int a = 1; a <= 9; ++a) {
        for (int b = a + 1; b <= 9; ++b) {
            for (int c = b + 1; c <= 9; ++c) {
                if ((10 * a + c) * b == (10 * c + b) * a) {
                    numerator *= a;
                    denominator *= b;
                }
            }
        }
    }

    cout << denominator / gcd(numerator, denominator) << '\n';
    return 0;
}
