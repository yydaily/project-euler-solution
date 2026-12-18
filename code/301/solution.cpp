#include <iostream>

using namespace std;

int count(int bits) {
    // Count strings without adjacent ones by their last bit.
    int zero = 1, one = 0;
    for (int i = 0; i < bits; ++i) {
        int next = zero + one;
        one = zero;
        zero = next;
    }
    // Removing zero and including 2^bits cancel each other.
    return zero + one;
}

int main() {
    cout << count(30) << '\n';
}
