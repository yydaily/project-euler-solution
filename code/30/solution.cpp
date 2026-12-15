#include <array>
#include <iostream>
using namespace std;

int main() {
    array<int, 10> fifthPowers{};
    for (int d = 0; d <= 9; ++d)
        fifthPowers[d] = d * d * d * d * d;

    // Seven digits can contribute at most 7 * 9^5, less than 1,000,000.
    const int limit = 6 * fifthPowers[9];
    int total       = 0;
    for (int n = 10; n <= limit; ++n) {
        int sum = 0;
        for (int digits = n; digits > 0; digits /= 10)
            sum += fifthPowers[digits % 10];
        if (sum == n)
            total += n;
    }
    cout << total << '\n';
    return 0;
}
