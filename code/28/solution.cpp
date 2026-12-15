#include <iostream>
using namespace std;

int main() {
    constexpr long long side   = 1001;
    constexpr long long layers = (side - 1) / 2;

    // The four corners of layer k sum to 4(2k + 1)^2 - 12k = 16k^2 + 4k + 4.
    const long long sumK       = layers * (layers + 1) / 2;
    const long long sumSquares = layers * (layers + 1) * (2 * layers + 1) / 6;
    cout << 1 + 16 * sumSquares + 4 * sumK + 4 * layers << '\n';
    return 0;
}
