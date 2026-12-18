#include <iostream>

using namespace std;
using i64 = long long;

i64 cards(int capacity, int rooms) {
    i64 need = 1;  // Last door to the exit.
    for (int i = 0; i < rooms; ++i) {
        i64 trips = need > 1 ? (need - 2) / (capacity - 2) : 0;
        need += 2 * trips + 1;
    }
    return need;
}

i64 solve() {
    i64 total = 0;
    for (int c = 3; c <= 40; ++c) total += cards(c, 30);
    return total;
}

int main() {
    cout << solve() << '\n';
}
