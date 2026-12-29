#include <iostream>
#include <vector>
using namespace std;

int main() {
    const int limit = 1000000;
    vector<int> lengths(limit);
    lengths[1] = 1;
    int best = 1;

    for (int start = 2; start < limit; ++start) {
        if (start % 2 == 0) {
            lengths[start] = 1 + lengths[start / 2];
        } else {
            // For odd n >= start, 3*n+1 is even and still above start.
            long long n = (3LL * start + 1) / 2;
            int steps = 2;
            while (n >= start) {
                if (n % 2 != 0) {
                    n = 3 * n + 1;
                    ++steps;
                }
                n /= 2;
                ++steps;
            }
            lengths[start] = steps + lengths[n];
        }
        if (lengths[start] > lengths[best])
            best = start;
    }
    cout << best << '\n';
    return 0;
}
