#include <algorithm>
#include <iostream>
#include <vector>
using namespace std;

int main() {
    // Each block holds nine decimal digits, least significant block first.
    constexpr long long base = 1000000000;
    vector<int> blocks{1};
    for (int left = 1000; left > 0; left -= 29) {
        const long long factor = 1LL << min(left, 29);
        long long carry = 0;
        for (int &block : blocks) {
            const long long value = block * factor + carry;
            block = value % base;
            carry = value / base;
        }
        if (carry)
            blocks.push_back(carry);
    }

    int sum = 0;
    for (int block : blocks)
        while (block > 0) {
            sum += block % 10;
            block /= 10;
        }
    cout << sum << '\n';
    return 0;
}
