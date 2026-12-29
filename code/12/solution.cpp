#include <iostream>
using namespace std;

int divisorCount(int n) {
    int count = 1;
    for (int d = 2; d * d <= n; d += (d == 2 ? 1 : 2)) {
        int exponent = 0;
        while (n % d == 0) {
            n /= d;
            ++exponent;
        }
        count *= exponent + 1;
    }
    return n > 1 ? 2 * count : count;
}

int main() {
    int left = 1;  // The right factor becomes the next left factor.
    for (int n = 1; ; ++n) {
        int b = n + 1;
        if (b % 2 == 0)
            b /= 2;
        int right = divisorCount(b);
        if (left * right > 500) {
            cout << 1LL * n * (n + 1) / 2 << '\n';
            return 0;
        }
        left = right;
    }
}
