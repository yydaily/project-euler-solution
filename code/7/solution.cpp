#include <cmath>
#include <iostream>
#include <vector>
using namespace std;

int main() {
    const int n = 10001;
    // Rosser and Schoenfeld's upper bound for the nth prime (n >= 6).
    const double logN = log(n);
    const int limit   = static_cast<int>(ceil(n * (logN + log(logN))));
    const int root    = static_cast<int>(sqrt(limit));

    // Index i represents the odd number 2*i + 1.
    vector<bool> composite((limit + 1) / 2);
    int count = 1;  // Count 2 separately.
    for (int p = 3; p <= limit; p += 2) {
        if (composite[p / 2])
            continue;
        if (++count == n) {
            cout << p << '\n';
            return 0;
        }
        if (p <= root) {
            for (int multiple = p * p; multiple <= limit; multiple += 2 * p)
                composite[multiple / 2] = true;
        }
    }
    return 0;
}
