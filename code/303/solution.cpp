#include <iostream>
#include <vector>

using namespace std;
using i64 = long long;

const int LIMIT = 10000;

i64 solve() {
    // Reuse the queue and stamp each visited remainder with the current n.
    vector<int> seen(LIMIT), queue(LIMIT);
    vector<i64> quotient(LIMIT), best(LIMIT + 1);
    i64 total = 0;
    for (int n = 1; n <= LIMIT; ++n) {
        if (n <= 2) best[n] = 1;
        else if (n % 10 == 0) best[n] = best[n / 10];
        else if (n % 5 == 0) best[n] = 2 * best[n / 5];
        else if (n % 2 == 0 && best[n / 2] % 2 == 0) best[n] = best[n / 2] / 2;
        else {
            queue[0] = 1;
            queue[1] = 2;
            seen[1] = seen[2] = n;
            int tail = 2;
            for (int head = 0; head < tail; ++head) {
                int value = 10 * queue[head], r = value % n;
                i64 q = 10 * quotient[head] + value / n;
                // The three children share a quotient unless one is a multiple.
                if (r == 0 || r + 2 >= n) {
                    best[n] = r == 0 ? q : q + 1;
                    break;
                }
                for (int child = r; child <= r + 2; ++child) {
                    if (seen[child] == n) continue;
                    seen[child] = n;
                    queue[tail] = child;
                    quotient[tail++] = q;
                }
            }
        }
        total += best[n];
    }
    return total;
}

int main() {
    cout << solve() << '\n';
}
