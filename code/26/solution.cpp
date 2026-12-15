#include <iostream>
using namespace std;

int cycleLength(int d) {
    // Factors of 2 and 5 only affect the non-repeating prefix.
    while (d % 2 == 0)
        d /= 2;
    while (d % 5 == 0)
        d /= 5;
    if (d == 1)
        return 0;

    int remainder = 10 % d;
    int length    = 1;
    while (remainder != 1) {
        remainder = remainder * 10 % d;
        ++length;
    }
    return length;
}

int main() {
    int bestDenominator = 2, longest = 0;
    for (int d = 999; d >= 2; --d) {
        // There are at most d - 1 nonzero remainders.
        if (d <= longest)
            break;
        int length = cycleLength(d);
        if (length >= longest) {
            bestDenominator = d;
            longest         = length;
        }
    }
    cout << bestDenominator << '\n';
    return 0;
}
