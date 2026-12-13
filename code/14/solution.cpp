#include <iostream>
#include <vector>
using namespace std;

int main() {
    const int limit = 1000000;
    vector<int> lengths(limit);
    lengths[1] = 1;
    int best = 1;

    for (int start = 2; start < limit; ++start) {
        long long n = start;
        int steps = 0;
        // All smaller starting numbers already have a known chain length.
        while (n >= start) {
            if (n % 2 == 0)
                n /= 2;
            else
                n = 3 * n + 1;
            ++steps;
        }

        lengths[start] = steps + lengths[n];
        if (lengths[start] > lengths[best])
            best = start;
    }
    cout << best << '\n';
    return 0;
}
