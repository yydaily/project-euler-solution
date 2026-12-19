#include <iostream>
#include <vector>

int solve(int rank) {
    // Fractional logarithms relative to log10(1.23), scaled by 10^18.
    const long long width = 3516573722837138LL;
    const long long up = 1879150140314262LL, down = 2331253109434583LL;
    int j = 90;
    long long x = 2794498318909637LL;
    for (int i = 1; i < rank; ++i) {
        if (x+up < width) {
            j += 196;
            x += up;
        } else if (x >= down) {
            j += 289;
            x -= down;
        } else {
            j += 485;
            x += up-down;
        }
    }
    return j;
}

int main() {
    std::cout << solve(678910) << '\n';
}
