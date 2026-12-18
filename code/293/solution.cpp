#include <iostream>
#include <vector>
#include <set>

using namespace std;
using i64 = long long;

const int LIMIT = 1000000000;
vector<int> primes;
set<int> offsets;

bool prime(int n) {
    for (int p : primes) {
        if (p > n / p)
            break;
        if (n % p == 0)
            return false;
    }
    return true;
}

void visit(i64 value, int index) {
    int p = primes[index];
    while (value * p < LIMIT) {
        value *= p;
        int offset = 3;
        while (!prime((int) value + offset))
            offset += 2;
        offsets.insert(offset);
        visit(value, index + 1);
    }
}

int solve() {
    // The next prime after value + 1 lies below 2 * LIMIT.
    for (int n = 2; n * n <= 2 * LIMIT; ++n)
        if (prime(n))
            primes.push_back(n);
    visit(1, 0);
    int total = 0;
    for (int offset : offsets)
        total += offset;
    return total;
}

int main() {
    cout << solve() << '\n';
}
