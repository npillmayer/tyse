// Package testproject creates temporary prepared projects for TySE package tests.
//
// Call [New] from a test to write a [Fixture] with HTML, ordered CSS, a member
// manifest, a resolved font mapping and real OpenType test fonts. The testing
// framework owns cleanup. The font lookup assumes the test working directory is
// two levels below the module root, as it is for TySE's internal package tests,
// with the opentype checkout beside tyse.
//
// To change valid fixture content, edit [Fixture.Files] and call [Fixture.Write]
// to recompute its inventory. To test malformed metadata, edit [Fixture.Descriptor]
// and call [Fixture.WriteDescriptor]. To test missing or tampered files, modify
// disk directly without rewriting the descriptor.
//
// Fixture paths and edits must be trusted test data. These helpers create consumer
// inputs directly; they do not invoke Hugo preparation or fontfind collection.
package testproject
