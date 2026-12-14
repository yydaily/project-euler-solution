#include <iostream>
#include <vector>
using namespace std;

int main() {
    constexpr int limit = 28123;
    vector<int> divisorSums(limit + 1);
    for (int d = 1; 2 * d <= limit; ++d)
        for (int multiple = 2 * d; multiple <= limit; multiple += d)
            divisorSums[multiple] += d;

    vector<int> abundant;
    for (int n = 1; n <= limit; ++n)
        if (divisorSums[n] > n)
            abundant.push_back(n);

    // The list is sorted. Keep one order per pair, including equal terms.
    bool canBeSum[limit + 1] = {};
    for (int a : abundant) {
        for (int b : abundant) {
            if (b > a || a + b > limit)
                break;
            canBeSum[a + b] = true;
        }
    }

    int total = 0;
    for (int n = 1; n <= limit; ++n)
        if (!canBeSum[n])
            total += n;
    cout << total << '\n';
    return 0;
}
