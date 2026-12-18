#include <iostream>
#include <vector>

using namespace std;
using i64 = long long;

const int LIMIT = 10000;

i64 solve() {
    // Reuse the queue and stamp each visited remainder with the current n.
    vector<int> seen(LIMIT), queue(LIMIT + 1);
    vector<i64> quotient(LIMIT + 1);
    i64 total = 0;
    for (int n = 1; n <= LIMIT; ++n) {
        int tail = 1;
        bool found = false;
        for (int head = 0; head < tail && !found; ++head) {
            for (int d = head == 0 ? 1 : 0; d <= 2; ++d) {
                int value = 10 * queue[head] + d;
                int r = value % n;
                i64 q = 10 * quotient[head] + value / n;
                if (r == 0) {
                    total += q;
                    found = true;
                    break;
                }
                if (seen[r] != n) {
                    seen[r] = n;
                    queue[tail] = r;
                    quotient[tail++] = q;
                }
            }
        }
    }
    return total;
}

int main() {
    cout << solve() << '\n';
}
