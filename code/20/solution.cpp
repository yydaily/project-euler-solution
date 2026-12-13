#include <iostream>
#include <numeric>
#include <vector>
using namespace std;

int main() {
    // Store the units digit first so carries move to the next digit.
    vector<int> digits{1};
    for (int factor = 2; factor <= 100; ++factor) {
        int carry = 0;
        for (int &digit : digits) {
            int value = digit * factor + carry;
            digit     = value % 10;
            carry     = value / 10;
        }
        while (carry > 0) {
            digits.push_back(carry % 10);
            carry /= 10;
        }
    }

    cout << reduce(digits.begin(), digits.end(), 0) << '\n';
    return 0;
}
