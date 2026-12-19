#include <algorithm>
#include <cmath>
#include <iostream>
#include <vector>
using namespace std;

long double sumShapes(int n, int left, int largest, vector<int>& rows) {
    if (left > 0) {
        long double sum = 0;
        for (int k = min(left, largest); k > 0; --k) {
            rows.push_back(k);
            sum += sumShapes(n, left - k, k, rows);
            rows.pop_back();
        }
        return sum;
    }
    if (rows.size() == 1) return 0;  // Stationary eigenvalue.
    int hooks = 1, first = 0, second = 0;
    for (int i = 0; i < (int)rows.size(); ++i) {
        for (int j = 0; j < rows[i]; ++j) {
            int hook = rows[i] - j;
            for (int k = i + 1; k < (int)rows.size(); ++k) hook += rows[k] > j;
            hooks *= hook;
            first += j - i;
            second += (j - i) * (j - i);
        }
    }
    int fact = 1;
    for (int i = 2; i <= n; ++i) fact *= i;
    int dim = fact / hooks, triples = n * (n - 1) * (n - 2) / 6;
    // gap = 6 * triples * (1 - eigenvalue), with multiplicity dim^2.
    int gap = 5 * triples - (n - 2) * first - second + n * (n - 1) / 2;
    return 6.0L * triples * dim * dim / gap;
}

int main() {
    vector<int> rows;
    cout << llround(sumShapes(11, 11, 11, rows)) << '\n';
}
