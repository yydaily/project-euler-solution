#include <iostream>
#include <vector>
using namespace std;

int properDivisorSum(int n) {
    if (n < 2)
        return 0;

    int sum = 1;
    for (int d = 2; d * d <= n; ++d) {
        if (n % d == 0) {
            sum += d;
            if (d * d != n)
                sum += n / d;
        }
    }
    return sum;
}

int main() {
    constexpr int limit = 10000;
    vector<int> sums(limit);
    // Start at 2*d to exclude d itself.
    for (int d = 1; 2 * d < limit; ++d)
        for (int multiple = 2 * d; multiple < limit; multiple += d)
            sums[multiple] += d;

    int total = 0;
    for (int a = 2; a < limit; ++a) {
        int b = sums[a];
        // Only a has to be below the limit.
        int sumB = b < limit ? sums[b] : properDivisorSum(b);
        if (a != b && sumB == a)
            total += a;
    }
    cout << total << '\n';
    return 0;
}
