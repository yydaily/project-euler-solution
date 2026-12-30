#include <iostream>
#include <algorithm>
#include <vector>
#include <cmath>
#include <iomanip>

using namespace std;
using i64 = long long;

double expected(int size, double p) {
    double q = 1 - p;
    // Larger first groups cannot improve on splitting into smaller groups.
    int bound = 1;
    while (bound < size && (bound + 1 + p / q) * pow(q, bound + 1) > 1) ++bound;

    vector<double> clear(bound + 1), weighted(bound + 1), cost(size + 1);
    for (int i = 0; i <= bound; ++i) clear[i] = pow(q, i);
    vector<int> choices{1};
    for (int n = 1; n <= size; ++n) {
        if (n > 1 && n <= bound) {
            double best = n;
            for (int k = 1; k < n; ++k) {
                double next = weighted[k] + (1 - clear[k]) * cost[n - k]
                            + clear[k] * weighted[n - k];
                best = min(best, next);
            }
            weighted[n] = 1 - clear[n] + best;
        }
        cost[n] = n;
        for (int k : choices)
            cost[n] = min(cost[n], 1 + weighted[k] + cost[n - k]);
        // Keep a whole group only if it beats every split into smaller groups.
        if (n > 1 && n <= bound && 1 + weighted[n] < cost[n]) {
            cost[n] = 1 + weighted[n];
            choices.push_back(n);
        }
    }
    return cost[size];
}

double solve() {
    double total = 0;
    for (int i = 1; i <= 50; ++i) total += expected(10000, i / 100.0);
    return total;
}

int main() {
    cout << fixed << setprecision(6) << solve() << '\n';
}
