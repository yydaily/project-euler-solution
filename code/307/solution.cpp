#include <iostream>
#include <iomanip>

using namespace std;

double probability(int k, int n) {
    // Start with no pairs, then replace two single defects by a pair.
    double term = 1;
    for (int i = 0; i < k; ++i)
        term *= (n - i) / (double) n;
    double safe = term;
    for (int pairs = 0; pairs < k / 2; ++pairs) {
        int singles = k - 2 * pairs;
        term *= singles * (singles - 1.0) / (2.0 * (pairs + 1) * (n - k + pairs + 1));
        safe += term;
    }
    return 1 - safe;
}

int main() {
    cout << fixed << setprecision(10) << probability(20000, 1000000) << '\n';
}
