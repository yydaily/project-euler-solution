#include <iostream>
#include <iomanip>
#include <stdexcept>

using namespace std;

double expected(int n) {
    // At k=floor(t/2) keep V(k) and its left and right increments.
    double value = 0, left = 0, right = 1, central = 1;
    for (int t = 2; t <= 2 * n; ++t) {
        int k = t / 2;
        double oldRight, ratio;
        if (t % 2 == 0) {
            value += right;
            left = right;
            oldRight = right * (k - 1) / k;
            central *= (2.0 * k - 1) / (2 * k);
            ratio = 2 * central;
        } else {
            oldRight = right;
            ratio = 2 * central / (1 + central);
        }
        right = (t - value) * ratio;
        // Check both slopes at the junction with the continuation line.
        if (oldRight > right + 1e-10 || right > left * (t - k) / k + 1e-10)
            throw logic_error("Invalid stopping boundary");
    }
    // One sheep must bleat before the first removal.
    return value + (right - left) / 2;
}

int main() {
    cout << fixed << setprecision(6) << expected(10000) << '\n';
}
