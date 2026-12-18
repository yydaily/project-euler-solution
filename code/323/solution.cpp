#include <iostream>
#include <cmath>
#include <iomanip>

using namespace std;

double expected(int bits) {
    double total = 0, missing = 1;
    // For 32 bits the tail after 64 rounds is at most 32 * 2^-63.
    for (int k = 0; k < 64; ++k) {
        total += 1 - pow(1 - missing, bits);
        missing /= 2;
    }
    return total;
}

int main() {
    cout << fixed << setprecision(10) << expected(32) << '\n';
}
