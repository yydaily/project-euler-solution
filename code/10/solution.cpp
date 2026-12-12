#include <iostream>
#include <vector>
using namespace std;

long long sumPrimesBelow(int limit) {
    if (limit <= 2)
        return 0;

    // Index i represents the odd number 2*i + 1.
    vector<bool> composite(limit / 2);
    for (int p = 3; 1LL * p * p < limit; p += 2) {
        if (composite[p / 2])
            continue;
        for (int multiple = p * p; multiple < limit; multiple += 2 * p)
            composite[multiple / 2] = true;
    }

    long long sum = 2;  // The only even prime.
    for (int p = 3; p < limit; p += 2)
        if (!composite[p / 2])
            sum += p;
    return sum;
}

int main() {
    cout << sumPrimesBelow(2000000) << '\n';
    return 0;
}
