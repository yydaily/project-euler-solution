#include <bitset>
#include <iostream>
#include <vector>
using namespace std;

int main() {
    constexpr int limit = 28123;
    vector<int> divisorSums(limit + 1);
    for (int d = 1; 2 * d <= limit; ++d)
        for (int multiple = 2 * d; multiple <= limit; multiple += d)
            divisorSums[multiple] += d;

    bitset<limit + 1> abundant, canBeSum;
    for (int n = 1; n <= limit; ++n)
        abundant[n] = divisorSums[n] > n;

    // At least one term of a valid pair is at most limit / 2.
    for (int a = 1; 2 * a <= limit; ++a)
        if (abundant[a])
            canBeSum |= abundant << a;

    int total = 0;
    for (int n = 1; n <= limit; ++n)
        if (!canBeSum[n])
            total += n;
    cout << total << '\n';
    return 0;
}
